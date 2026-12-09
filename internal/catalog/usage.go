package catalog

import "path/filepath"

// UsageIndex holds what is needed to match a session's loads to catalog items.
type UsageIndex struct {
	Items []IndexItem
	// Paths maps a file or folder path to the items found or placed there.
	Paths map[string][]int64
	// Workspaces maps an item to the keys of the workspaces it was found in.
	Workspaces map[int64][]string
}

type IndexItem struct {
	ID              int64
	Key, Kind, Name string
}

func (c *Catalog) UsageIndex() (UsageIndex, error) {
	idx := UsageIndex{Paths: map[string][]int64{}}
	rows, err := c.db.Query(`SELECT id, key, kind, name FROM catalog_items ORDER BY id`)
	if err != nil {
		return idx, err
	}
	for rows.Next() {
		var it IndexItem
		if err := rows.Scan(&it.ID, &it.Key, &it.Kind, &it.Name); err != nil {
			rows.Close()
			return idx, err
		}
		idx.Items = append(idx.Items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return idx, err
	}
	rows, err = c.db.Query(`SELECT DISTINCT v.item_id, o.path FROM catalog_origins o JOIN catalog_versions v ON v.id=o.version_id
		UNION SELECT DISTINCT p.item_id, j.path FROM catalog_projections j JOIN catalog_placements p ON p.id=j.placement_id
		UNION SELECT p.item_id, b.target FROM catalog_rule_blocks b JOIN catalog_placements p ON p.id=b.placement_id
			WHERE b.active=1 AND b.target IN (SELECT target FROM catalog_rule_blocks WHERE active=1 GROUP BY target HAVING COUNT(*)=1)`)
	if err != nil {
		return idx, err
	}
	seen := map[string]map[int64]bool{}
	for rows.Next() {
		var id int64
		var path string
		if err := rows.Scan(&id, &path); err != nil {
			rows.Close()
			return idx, err
		}
		path = filepath.Clean(path)
		if seen[path] == nil {
			seen[path] = map[int64]bool{}
		}
		if !seen[path][id] {
			seen[path][id] = true
			idx.Paths[path] = append(idx.Paths[path], id)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return idx, err
	}
	idx.Workspaces, err = c.ItemWorkspaceKeys()
	return idx, err
}
