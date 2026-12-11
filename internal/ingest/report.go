package ingest

import (
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/catalog"
)

type Report struct {
	SourceIDs                                                             []int64
	Listed, Ingested, NewItems, NewVersions, Placed, Builtin, InlineHooks int
	Skipped                                                               map[string]int
}

func (r Report) Result(label string) api.ScanResult {
	var id int64
	if len(r.SourceIDs) > 0 {
		id = r.SourceIDs[0]
	}
	skipped := r.Skipped
	if skipped == nil {
		skipped = map[string]int{}
	}
	return api.ScanResult{SourceID: id, Label: label, Listed: r.Listed, Ingested: r.Ingested, NewItems: r.NewItems, NewVersions: r.NewVersions, Skipped: skipped}
}

func newReport() Report { return Report{Skipped: map[string]int{}} }

func (r *Report) add(ref catalog.Ref) {
	r.Ingested++
	if ref.NewItem {
		r.NewItems++
	}
	if ref.NewVersion {
		r.NewVersions++
	}
}

func (r *Report) skip(reason string) { r.Skipped[reason]++ }

func (r Report) Counts() map[string]int {
	skipped := 0
	for _, n := range r.Skipped {
		skipped += n
	}
	return map[string]int{"listed": r.Listed, "ingested": r.Ingested, "new_items": r.NewItems, "new_versions": r.NewVersions,
		"placed": r.Placed, "builtin": r.Builtin, "skipped": skipped, "inline_hooks": r.InlineHooks}
}

func (r Report) Write(w io.Writer, title string) {
	c := r.Counts()
	fmt.Fprintf(w, "%s: %d listed · %d in catalog (%d new items, %d new versions) · %d placed · %d built in · %d not ingested\n",
		title, c["listed"], c["ingested"], c["new_items"], c["new_versions"], c["placed"], c["builtin"], c["skipped"])
	for _, reason := range slices.Sorted(maps.Keys(r.Skipped)) {
		fmt.Fprintf(w, "  %5d  %s\n", r.Skipped[reason], reason)
	}
	if r.InlineHooks > 0 {
		fmt.Fprintf(w, "  %5d  hook entries with no script file (inline commands)\n", r.InlineHooks)
	}
}
