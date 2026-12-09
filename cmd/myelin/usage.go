package main

import (
	"cmp"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/catalog"
	"github.com/fernandoduro/myelin/internal/store"
	loadusage "github.com/fernandoduro/myelin/internal/usage"
)

type usageOptions struct {
	Days      int
	Workspace string
	Kind      string
	Filter    loadusage.Filter
	Now       func() time.Time
}

func printUsage(st *store.Store, c *catalog.Catalog, o usageOptions, out io.Writer) error {
	if o.Days < 0 {
		return fmt.Errorf("--days must be 0 or more")
	}
	var since time.Time
	if o.Days > 0 {
		now := time.Now
		if o.Now != nil {
			now = o.Now
		}
		since = now().AddDate(0, 0, -o.Days)
	}
	var wsID int64
	var err error
	switch o.Workspace {
	case "":
	case "global":
		if wsID, err = c.GlobalWorkspace(); err != nil {
			return err
		}
	default:
		workspaces, err := c.Workspaces()
		if err != nil {
			return err
		}
		if wsID, err = usageWorkspace(workspaces, o.Workspace); err != nil {
			return err
		}
	}
	u, err := loadusage.Load(st, c, since, o.Filter)
	if err != nil {
		return err
	}
	items, err := c.Items(catalog.ItemFilter{Kind: o.Kind})
	if err != nil {
		return err
	}
	byID := map[int64]api.UsageCounts{}
	for _, it := range u.Items {
		if wsID == 0 || o.Workspace == "global" {
			byID[it.ItemID] = it.UsageCounts
			continue
		}
		for _, w := range it.ByWorkspace {
			if w.WorkspaceID == wsID {
				byID[it.ItemID] = w.UsageCounts
			}
		}
	}
	for _, w := range u.Workspaces {
		if wsID == 0 || w.WorkspaceID == wsID {
			fmt.Fprintf(out, "workspace %d  %d sessions  %d tokens\n", w.WorkspaceID, w.Sessions, w.Tokens)
		}
	}
	type row struct {
		key string
		c   api.UsageCounts
	}
	var rows []row
	for _, it := range items {
		if c, ok := byID[it.ID]; ok {
			rows = append(rows, row{it.Key, c})
		}
	}
	slices.SortFunc(rows, func(a, b row) int {
		return cmp.Or(cmp.Compare(a.c.UsedSessions, b.c.UsedSessions), cmp.Compare(b.c.ContextTokens, a.c.ContextTokens), cmp.Compare(a.key, b.key))
	})
	fmt.Fprintln(out, "listed  context-tokens(est)  used  last-used   item")
	for _, r := range rows {
		last := "-"
		if !r.c.LastUsed.IsZero() {
			last = r.c.LastUsed.Format("2006-01-02")
		}
		fmt.Fprintf(out, "%6d  %19d  %4d  %-10s  %s\n", r.c.ListedSessions, r.c.ContextTokens, r.c.UsedSessions, last, r.key)
	}
	return nil
}

func usageWorkspace(workspaces []api.Workspace, arg string) (int64, error) {
	id, numErr := strconv.ParseInt(arg, 10, 64)
	clean := filepath.Clean(arg)
	if abs, err := filepath.Abs(arg); err == nil {
		clean = abs
	}
	for _, w := range workspaces {
		if numErr == nil && w.ID == id {
			return w.ID, nil
		}
		for _, p := range w.Paths {
			if filepath.Clean(p) == clean {
				return w.ID, nil
			}
		}
	}
	return 0, fmt.Errorf("no workspace %q; run `myelin env workspaces`", arg)
}
