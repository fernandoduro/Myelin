package catalog

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/fernandoduro/myelin/internal/refs"
)

var mentionKinds = map[string]bool{"skill": true, "rule": true, "plugin": true}

func writeMentions(tx *sql.Tx, versionID int64, files []File) error {
	in := make([]refs.File, 0, len(files))
	for _, f := range files {
		if !f.Absent {
			in = append(in, refs.File{Path: f.Path, Content: f.Content})
		}
	}
	for _, m := range refs.Extract(in) {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO catalog_mentions(version_id, form, text, agent, file, line) VALUES(?,?,?,?,?,?)`,
			versionID, m.Form, m.Text, m.Agent, m.File, m.Line); err != nil {
			return err
		}
	}
	_, err := tx.Exec(`UPDATE catalog_versions SET mentions_at=? WHERE id=?`, time.Now().Unix(), versionID)
	return err
}

func (c *Catalog) backfillMentions() error {
	type pending struct {
		id   int64
		kind string
	}
	var migrated int
	if err := c.db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('catalog_versions') WHERE name='mentions_at'`).Scan(&migrated); err != nil || migrated == 0 {
		return err
	}
	rows, err := c.db.Query(`SELECT v.id, i.kind FROM catalog_versions v JOIN catalog_items i ON i.id=v.item_id WHERE v.mentions_at=0`)
	if err != nil {
		return err
	}
	var todo []pending
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.id, &p.kind); err != nil {
			rows.Close()
			return err
		}
		todo = append(todo, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, p := range todo {
		var files []File
		if mentionKinds[p.kind] {
			if files, err = c.VersionFiles(p.id); err != nil {
				log.Printf("catalog: mentions for version %d skipped: %v", p.id, err)
				files = nil
			}
		}
		tx, err := c.db.Begin()
		if err != nil {
			return err
		}
		if err := writeMentions(tx, p.id, files); err != nil {
			tx.Rollback()
			return fmt.Errorf("mentions for version %d: %w", p.id, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
