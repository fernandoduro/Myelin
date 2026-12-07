package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/fernandoduro/myelin/agent-inventory/scan"
	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/catalog"
	"github.com/fernandoduro/myelin/internal/ingest"
	"github.com/fernandoduro/myelin/internal/store"
)

type catalogEnv struct {
	Home, DataDir, Host, CodexHome string
	Scan                           scan.Config
	CursorUserDirs                 []string
	Out                            io.Writer
}

type multi []string

func (m *multi) String() string { return fmt.Sprint([]string(*m)) }
func (m *multi) Set(value string) error {
	*m = append(*m, value)
	return nil
}

func catalogMain(args []string, home, dataHome string) error {
	env, err := newCatalogEnv(home, dataHome)
	if err != nil {
		return err
	}
	return runCatalog(args, env)
}

func newCatalogEnv(home, dataHome string) (catalogEnv, error) {
	host, err := os.Hostname()
	if err != nil {
		return catalogEnv{}, err
	}
	codexHome := envOr("CODEX_HOME", filepath.Join(home, ".codex"))
	return catalogEnv{
		Home: home, DataDir: filepath.Join(dataHome, "myelin"), Host: host, CodexHome: codexHome, Out: os.Stdout,
		Scan: scan.Config{ClaudeHome: envOr("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude")), CodexHome: codexHome,
			CursorHome: filepath.Join(home, ".cursor"), HermesHome: envOr("HERMES_HOME", defaultHermesHome(home, dataHome)), SharedHome: filepath.Join(home, ".agents")},
		CursorUserDirs: scan.CursorUserDirs(home),
	}, nil
}

type machineScan struct {
	Roots, Workspaces      []string
	Depth                  int
	NoSessions, NoSetRepos bool
}

// scanMachine reports this machine first, then the set-repo branches unless NoSetRepos.
func scanMachine(st *store.Store, c *catalog.Catalog, env catalogEnv, o machineScan) ([]ingest.Report, error) {
	cfg := env.Scan
	if !o.NoSessions {
		sessions, err := st.Sessions()
		if err != nil {
			return nil, err
		}
		for _, session := range sessions {
			if session.Cwd != "" {
				cfg.Workspaces = append(cfg.Workspaces, session.Cwd)
			}
		}
		cfg.Workspaces = append(cfg.Workspaces, scan.CursorWorkspaces(cfg.CursorHome, env.CursorUserDirs)...)
	}
	for _, root := range o.Roots {
		cfg.Workspaces = append(cfg.Workspaces, scan.ScanRepos(absolute(root), o.Depth)...)
	}
	for _, dir := range o.Workspaces {
		cfg.Workspaces = append(cfg.Workspaces, absolute(dir))
	}
	slices.Sort(cfg.Workspaces)
	cfg.Workspaces = slices.Compact(cfg.Workspaces)
	report, err := ingest.Scan(c, ingest.LocalConfig{Scan: cfg, Host: env.Host})
	if err != nil {
		return nil, err
	}
	reports := []ingest.Report{report}
	if !o.NoSetRepos {
		branches, err := ingest.Branches(c, ingest.DefaultSetRepos(env.Home, env.CodexHome), env.Host)
		if err != nil {
			return reports, err
		}
		reports = append(reports, branches)
	}
	return reports, nil
}

func runCatalog(args []string, env catalogEnv) error {
	if len(args) == 0 {
		return fmt.Errorf("catalog needs scan, import, export, list, show or status")
	}
	if env.Out == nil {
		env.Out = io.Discard
	}
	sub := args[0]
	fs := flag.NewFlagSet("catalog "+sub, flag.ContinueOnError)
	fs.SetOutput(env.Out)
	data := fs.String("data", env.DataDir, "data directory")
	var workspaces, scanRoots multi
	var depth *int
	var noSessions, noSetRepos *bool
	if sub == "scan" {
		fs.Var(&workspaces, "workspace", "additional workspace")
		fs.Var(&scanRoots, "scan", "root to find git workspaces under")
		depth = fs.Int("depth", 4, "maximum scan depth")
		noSessions = fs.Bool("no-sessions", false, "do not add workspaces from sessions")
		noSetRepos = fs.Bool("no-set-repos", false, "do not read set repo branches")
	}
	kind := fs.String("kind", "", "list: only this kind")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if !slices.Contains([]string{"scan", "status", "import", "export", "list", "show", "refs"}, sub) {
		return fmt.Errorf("unknown catalog command %q", sub)
	}
	if (sub == "import" || sub == "export") && len(fs.Args()) != 1 {
		return fmt.Errorf("catalog %s needs one inventory file", sub)
	}
	if (sub == "show" || sub == "refs") && len(fs.Args()) != 1 {
		return fmt.Errorf("catalog %s needs one item key or ID", sub)
	}
	if sub != "import" && sub != "export" && sub != "show" && sub != "refs" && len(fs.Args()) != 0 {
		return fmt.Errorf("catalog %s takes no positional arguments", sub)
	}
	st, err := store.Open(filepath.Join(*data, "myelin.db"))
	if err != nil {
		return err
	}
	defer st.Close()
	c, err := catalog.Open(st.DB())
	if err != nil {
		return err
	}
	switch sub {
	case "list":
		items, err := c.Items(catalog.ItemFilter{Kind: *kind})
		if err != nil {
			return err
		}
		for _, it := range items {
			fmt.Fprintf(env.Out, "%d  %s  %s  %s\n", it.ID, it.Key, strings.Join(it.Tools, ","), it.Description)
		}
		return nil
	case "show":
		return showItem(c, fs.Arg(0), env.Out)
	case "refs":
		return printRefs(c, fs.Arg(0), env.Out)
	case "export":
		return exportCatalog(c, fs.Arg(0), env.Host, env.Out)
	case "scan":
		reports, err := scanMachine(st, c, env, machineScan{Roots: scanRoots, Workspaces: workspaces, Depth: *depth, NoSessions: *noSessions, NoSetRepos: *noSetRepos})
		for i, report := range reports {
			report.Write(env.Out, []string{"this machine", "set-repo branches"}[i])
		}
		if err != nil {
			return err
		}
	case "import":
		report, err := ingest.Import(c, fs.Args()[0])
		if err != nil {
			return err
		}
		report.Write(env.Out, "inventory")
	case "status":
		status, err := c.Status()
		if err != nil {
			return err
		}
		fmt.Fprintln(env.Out, "sources")
		for _, source := range status.Sources {
			fmt.Fprintf(env.Out, "  %-7s %-28s %s  listed %d ingested %d\n", source.Kind, source.Label, source.UpdatedAt.Format("2006-01-02 15:04"), source.Counts["listed"], source.Counts["ingested"])
		}
		fmt.Fprintf(env.Out, "findings on this machine: unmanaged %d · built in %d · not ingested %d · unaccounted %d\n",
			status.States["unmanaged"], status.States["builtin"], status.States["not_ingested"], status.Unaccounted)
		reasons := make([]string, 0, len(status.Reasons))
		for reason := range status.Reasons {
			reasons = append(reasons, reason)
		}
		slices.Sort(reasons)
		for _, reason := range reasons {
			fmt.Fprintf(env.Out, "  not ingested: %d  %s\n", status.Reasons[reason], reason)
		}
		if status.Unaccounted > 0 {
			return fmt.Errorf("%d findings have no outcome", status.Unaccounted)
		}
	}
	return nil
}

func absolute(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}

func showItem(c *catalog.Catalog, arg string, w io.Writer) error {
	id, err := strconv.ParseInt(arg, 10, 64)
	if err != nil {
		if id, err = c.ItemIDByKey(arg); err != nil {
			return fmt.Errorf("no item %q: %w", arg, err)
		}
	}
	info, err := c.ItemInfo(id)
	if err != nil {
		return err
	}
	version, err := c.LatestVersion(id)
	if err != nil {
		return err
	}
	files, err := c.VersionFiles(version)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s  (%s, version %d)\n", info.Key, strings.Join(info.Tools, ","), version)
	for _, f := range files {
		fmt.Fprintf(w, "\n== %s ==\n%s", f.Path, f.Content)
		if len(f.Content) > 0 && f.Content[len(f.Content)-1] != '\n' {
			fmt.Fprintln(w)
		}
	}
	return nil
}

func scanResults(st *store.Store, c *catalog.Catalog, env catalogEnv, req api.ScanRequest) ([]api.ScanResult, error) {
	o := machineScan{Depth: 4}
	if req.ScanRoot != "" {
		if !filepath.IsAbs(req.ScanRoot) {
			return nil, fmt.Errorf("folder to scan must be an absolute path: %q", req.ScanRoot)
		}
		if info, err := os.Stat(req.ScanRoot); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("folder to scan is not a folder: %q", req.ScanRoot)
		}
		o.Roots = []string{req.ScanRoot}
	}
	reports, err := scanMachine(st, c, env, o)
	if err != nil {
		return nil, err
	}
	out := make([]api.ScanResult, 0, len(reports))
	for i, report := range reports {
		out = append(out, report.Result([]string{"this machine", "set-repo branches"}[i]))
	}
	return out, nil
}

func printRefs(c *catalog.Catalog, arg string, w io.Writer) error {
	id, err := strconv.ParseInt(arg, 10, 64)
	if err != nil {
		if id, err = c.ItemIDByKey(arg); err != nil {
			return fmt.Errorf("no item %q: %w", arg, err)
		}
	}
	r, err := c.Refs(id, 0)
	if err != nil {
		return err
	}
	for _, section := range []struct {
		title string
		edges []api.RefEdge
	}{{"uses", r.Uses}, {"used by", r.UsedBy}, {"dropped", r.Dropped}} {
		fmt.Fprintln(w, section.title)
		for _, e := range section.edges {
			fmt.Fprintf(w, "  %-8s %-40s %s  %s\n", e.Kind, e.Name, strings.Join(e.Forms, ","), e.Evidence)
		}
	}
	fmt.Fprintln(w, "external")
	for _, e := range r.External {
		fmt.Fprintf(w, "  %-8s %-40s %s\n", e.Kind, e.Text, e.Evidence)
	}
	return nil
}
