# Myelin

You probably run very different projects side by side: a Flutter app, its Go backend, a WordPress marketing site, a Laravel CRM. Over time you also collect skills, rules, hooks, memories and plugins for your AI coding agents. Most of them are global, so every project loads all of them: the Laravel skill shows up in the Flutter app, and a hook written for one repo gets in the way in another.

**myelin** gives you one place to see and control that, for Claude Code, Codex, Cursor and Hermes:

- **See** what each project actually loads, and what comes from Global.
- **Catalog** every skill, rule, memory, hook and plugin, with its versions and where each came from.
- **Control** it: turn an item on globally or for one project, keep a global item out of a project, or park it in the catalog, inactive, until you need it again.

It also shows how many tokens each piece of work spent (Claude Code, Codex and Hermes sessions), what each skill and rule costs to carry and how often it is used, and it can scan a teammate's machine so you can bring their skills into your catalog.

Myelin is the coating on nerve fibres that makes signals travel faster and cost less. The brain lays it down along the paths it actually uses; this tool does the same for your agents.

![A project in the Environment view: the Flutter, Laravel and WordPress skills are excluded from the Go API](docs/images/environment-project.png)

The database and web UI run on your machine; the UI binds to loopback by default. Catalog scanning and rule-based session grouping need no model or API key. Optional judging, suggestions and location probes can call model providers. See [Privacy](#privacy).

## What it looks like

The catalog keeps every version of an item, including one imported from a teammate's machine, and places it globally or in a project for the tools you pick:

![A catalog item with three versions, active in Global for Claude and Codex](docs/images/catalog-item.png)

Sessions are grouped by piece of work, with token totals per model:

![The Sessions view: groups with token totals, one opened](docs/images/sessions.png)

**Scan a machine** downloads a read-only scanner for macOS, Linux or Windows and imports the file it writes:

![The Scan a machine dialog with the macOS download and the command to run](docs/images/scan-a-machine.png)

The screenshots come from a demo machine with four made-up projects.

## Adding another agent

Support for a tool is spread over a few places: a session reader in `internal/source/<tool>` (Claude Code, Codex and Hermes have one; Cursor sessions are not read yet), its skill, rule and hook folders in `internal/locations/locations.json`, how its files are recognized in `internal/ingest/classify.go`, and the writers and per-project switches in `internal/environment` (`capabilities.go` lists which switches exist). Adding another agent means adding it to those. The repo is MIT-licensed: fork it and make it fit your setup.

## Safety model

myelin edits the files your agents load, so it is built to be safe to point at a real setup:

- Every change is a dry run first. In the UI, apply sends the dry run's digest, and a plan that changed since you reviewed it is refused. In the CLI, pass the printed digest back with `--expect`.
- Every applied action is backed up under the data folder's `backups/` before anything is written, and `myelin env restore RUN` puts it back. Backups are never pruned.
- myelin owns only what it wrote: exact config entries, marked blocks, recorded files. Text outside its markers, and entries it did not create, are never touched. When an owned item changes on disk, myelin reports drift, and you choose between adopting the change and reverting it.
- Files are written atomically. Each target is rechecked by sha256 right before the rename, and symlinks are never written through.
- Nothing is written until the per-machine location table (`internal/locations/locations.json`) has been confirmed with `myelin env probe-locations`.
- Scanning and browsing the catalog never change agent files.

## Build and first run

Install Go 1.26.2 or newer. Node is needed only to rebuild the web UI; the built assets are committed. Myelin reads the local configuration of whichever supported agents you use, so you do not need to install all four. No TypeSafe account or API key is needed for the steps below.

    go build -o myelin ./cmd/myelin    # uses the committed web assets; no scanner downloads
    make build                          # rebuilds the web UI (Node), the scanner downloads, then the binary
    make test                           # Go tests for both modules, then the UI tests

From the repository root, build the binary, then run:

    ./myelin sweep --no-judge                  # read Claude Code, Codex and Hermes sessions; link by rules only
    ./myelin catalog scan                      # catalog this machine's agent files
    ./myelin catalog scan --workspace /path/to/project  # include a project with no recorded session
    ./myelin status                            # inspect session and grouping counts
    ./myelin serve                             # open http://127.0.0.1:7790

`catalog scan` does not call JEV. It scans global agent files and discovers project folders from stored sessions and Cursor workspaces. Use `--workspace DIR` for a specific project or `--scan DIR` to find git projects under a directory. You can scan without sweeping first, but then project discovery relies on Cursor workspaces and those explicit paths. The scan builds the catalog in Myelin's local database; it does not place items into agent configuration.

The UI lets you inspect sessions, catalog items and workspaces after these steps. To activate a catalog item, first confirm where agents load skills with `./myelin env probe-locations --apply`. The current probe requires working Claude and Codex CLIs, calls their models, and asks for a Cursor answer file. It runs Claude on `haiku` and Codex on `gpt-6-luna`, both at low effort; override them with `--claude-model` and `--codex-model` (or `MYELIN_CLAUDE_PROBE_MODEL` and `MYELIN_CODEX_PROBE_MODEL`), which `env loaded-skills` also reads. If Codex rejects its model, the probe retries once with Codex's default model and says so in its output. Complete it with `./myelin env probe-finish RUN --cursor-answer FILE --out locations.json`, using the run ID it printed and the Cursor check instructions. Pass `--locations locations.json` to `serve` and `env` commands that change placements. Actions show a dry run before they write agent files; the [Safety model](#safety-model) explains the digest and backups.

JEV is optional for session grouping. With `--no-judge` or no TypeSafe key, continuations, shared PR or issue references, shared non-default branches and the other [rule links](#sessions) still work. Ambiguous pairs remain pending; you can merge or split groups in the UI. A plain `./myelin sweep` automatically uses `TYPESAFE_API_KEY` if set, or a key in Hermes's `.env` if present, and sends ambiguous pairs to TypeSafe JEV. `--no-judge` prevents those calls even when a key exists. The limit is 500 attempts per sweep unless you set `--max-judgments`; [Privacy](#privacy) lists the data sent.

## Sessions

Sessions are grouped by piece of work. Each group shows token totals by provider and model, with a drill-down to its sessions. Automatic links are certain evidence only: a continuation or resume, a shared PR or issue, a shared non-default branch, a shared Vault note, or a Hermes session started from a Claude session in the same folder. Your edits (merge, split, detach, nest, rename, unlink) are stored as decisions and win over automatic links on every later sweep.

A session's **Delete…** button removes it from myelin and keeps it out of later sweeps, without touching its transcript. With a second confirmation, it can also delete the transcript: the JSONL file for Claude Code or Codex, only when the file lies inside that tool's own folder and holds no other session, or the Hermes session through `hermes sessions delete`, which may also delete its delegated child sessions.

Groups sort by most recent activity, or by most tokens. Token counts are usage as recorded by each tool, deduplicated per API request. They are not a bill.

## Scan a machine

The **Scan a machine** button in the top bar fills the catalog from this machine or another one.

- **This machine** runs the same scan as `myelin catalog scan`, optionally also reading every git repo under a folder you name.
- **Another machine** downloads [`agent-inventory`](agent-inventory/README.md) for macOS (Apple Silicon or Intel), Linux (x64 or ARM) or Windows (x64), with the command to run it there. Import the JSON file it writes through the same dialog. Each result has a **Show in Catalog** button that opens the Catalog filtered to that machine.

The downloads are built by `make build` and embedded in the binary, about 15 MB in all. A plain `go build` leaves them out, and the dialog says so. The programs are not signed: macOS needs the `xattr` step the dialog shows, and Windows may ask you to confirm with More info, then Run anyway.

## Environment

The **Environment** view lists the skills, rules, memories, hooks and plugins found in each workspace and in the catalog. It shows which files are already in the catalog, which are built into a tool, and why a file was not ingested. A catalog item can have several versions, from this machine or from imported inventories, with their origins and file diffs.

From the same view you activate items globally or per project, see drift between the catalog and the files on disk, take a workspace over, and restore backups. Workspaces and catalog items sort by recent session activity, or by name.

## What each item costs

The Environment and Catalog views tie token usage to workspaces and to the skills and rules sessions carried. Hover any underlined label for what it counts.

- **Per workspace:** the tokens of the sessions that ran in it. Global counts every session.
- **Carried, and context tokens:** the sessions whose context held the item (a skill's entry in the skill list, or a rule's whole text), and an estimate of what holding it cost: its size in characters ÷ 4, times each of those sessions' model requests. Most of it is cache reads, which cost less than fresh input. It is an estimate, not a bill.
- **Used:** the sessions that used a skill, through Claude Code (its Skill tool or a typed `/name`) or by Codex reading its `SKILL.md`. The tokens next to it are those sessions' totals, spent on the whole task, not on the skill. Rules have no use event.

**Most context, least used** puts first the items that are used least and cost the most to carry: the ones to exclude from a project or deactivate first. **Token window** switches between the last 30 days and all time.

    ./myelin catalog usage [--days 30] [--workspace PATH] [--kind skill] [--model MODEL] [--effort EFFORT]

These numbers come from Claude Code (its `skill_listing` and `instructions` records and `Skill` calls) and Codex (its `world_state` record and `SKILL.md` reads). Hermes and Cursor sessions are not read for them yet. Claude Code strips HTML comments before loading a file, so the rule blocks inside a project's `CLAUDE.md` cannot be told apart; a rule file myelin placed on its own is matched by its path. Codex records its `AGENTS.md` text without a path: marked blocks count by key and an `AGENTS.md` generated by rules-build counts by `RULES.md` section, but other Codex `AGENTS.md` text is not tied to a rule. Older transcripts without a skill list count only skill uses. A session whose transcript was deleted before myelin re-read it keeps its tokens but has no record of what it carried or used, so under All time an item used only in such sessions can show as unused.

## Command line

Everything the Environment view does is also a command. Items are named by catalog key (`skill:NAME`, `rule:RULES.md#SECTION`, `plugin:NAME@MARKET`) or ID; workspaces by `global`, ID or path. Changes are dry runs until `--apply`.

    ./myelin catalog list [--kind skill]                # every catalog item with its tools and description
    ./myelin catalog show skill:NAME                    # the item's latest version in full
    ./myelin catalog import FILE.json                   # a teammate's inventory (see agent-inventory/)
    ./myelin env workspaces
    ./myelin env status global                          # every item in a workspace and its state
    ./myelin env imports /path/to/project               # only what is placed there
    ./myelin env activate skill:NAME /path/to/project   # add to a project (or `global`); --tools Claude,Codex
    ./myelin env activate skill:NAME global --drop-tools Cursor   # stop projecting it for one tool
    ./myelin env deactivate skill:NAME global
    ./myelin env blank /path/to/project                 # exclude every Global item that has a per-project switch
    ./myelin env blank /path/to/project --undo
    ./myelin env take-over global                       # claim what is already there
    ./myelin env update-sources                         # pull edits from edit locations
    ./myelin env backups
    ./myelin env restore RUN --apply

`--tools` adds tools to an item's existing placement and never removes one; a new placement gets exactly the tools named. `--drop-tools` is the only way to remove a tool, and its dry run lists every copy it would delete.

`blank` reports each item it keeps because its tool has no per-project switch (Codex skills, Cursor). MCP servers, agents and Codex features are not catalog items and are not switched off.

### Suggest

`suggest` reads a folder's manifests (composer.json, package.json, go.mod, Cargo.toml, pyproject.toml, Gemfile, Docker files, WordPress headers, the git remote) into facts such as `laravel react go github`. It then lists the Global skills and rules whose tags fit:

| Tag | Placed |
|---|---|
| `core` | in any project |
| `stack:<x>` | only when the project uses x |
| `needs:git`, `needs:github`, `needs:docker` | only when the project has it |
| `extra` | listed, placed only with `--all` |
| `personal`, `skip` | never |

Tags live in `$XDG_CONFIG_HOME/myelin/tags.tsv`, one line per item: `kind<TAB>id<TAB>tags<TAB>source`, where id is the skill name, `rules/<section>` or `runtime/<tool>`. Claude Haiku, run through the `claude` CLI, tags each item that has no line once (source `auto`; `--no-model` skips this). `--scope brief.md` also asks it which technologies a written brief implies.

    ./myelin env suggest /path/to/project [--stack laravel,github] [--scope brief.md] [--apply [--all]]

In the web UI, a project workspace's **Suggest** button shows the same list and adds the checked items to the project. It never calls the model, so it only counts untagged items; run the command once to tag them.

### Profiles and sharing

A profile is a named set of placements. `save` records what is active in a workspace, `apply` places the same items with the same tools in another workspace (skipping what is already there), and `remove` deactivates them. Profiles are JSON files under the data folder's `profiles/`.

    ./myelin env profile save web /path/to/project --apply
    ./myelin env profile apply web /path/to/other-project --apply
    ./myelin env profile remove web /path/to/other-project --apply
    ./myelin env profile show web

`myelin catalog export FILE` writes the skills and `RULES.md` sections active in Global as an `agent-inventory/2` file, with secrets masked, for a teammate's `catalog import`. To bring in a teammate's whole setup, use [`agent-inventory`](agent-inventory/README.md).

### Edit locations

An item can have an edit location: a folder you edit directly for a skill, or the script file for a hook. Set it from the item panel or with `myelin env action '{"Action":"set_source","ItemID":12,"Path":"/path/to/folder"}'`. The catalog shows `newer in source` when that location differs from the catalog version, and a placement shows `Update from source` when it is behind.

`myelin env update-sources` updates every placement that is behind its edit location. Choosing a version for a placement pins it, so it stops following the source; `Follow source` unpins it.

## What each kind manages

### Skills

Skills are copied into each tool's skill folder, globally or per project. Project paths are added to the repo's `.git/info/exclude`, never to `.gitignore`.

### Rules

Global rules live as marked blocks (`<!-- myelin:item <key> -->` … `<!-- /myelin:item -->`): one block per rule in Codex's `~/.codex/AGENTS.md`, and one file per rule in Claude's `~/.claude/rules/`, so a project can exclude a single rule from Claude. Project rules are blocks in each worktree's `CLAUDE.md` (Claude) or `AGENTS.md` (Codex, Cursor), and `.mdc` rules are files in `.cursor/rules/`. A tracked target is refused, and a target myelin creates is added to `.git/info/exclude`.

A rule's edit location is a file, or one section of a sectioned `RULES.md` written as `path#section`. `myelin env update-rules` follows whole section files: a new section becomes a Global rule for its siblings' tools, a deleted one is deactivated, and changed text is written into every block. `Take over rules` replaces a generated `AGENTS.md` (one starting with `<!-- Generated by rules-build`), and refuses with nothing written when the files do not match that layout. Owned blocks drift as `changed`, `missing` or `unreadable`. Global Cursor rules and Codex execution-policy `.rules` files are not managed.

    ./myelin env take-over global --kind rule
    ./myelin env update-rules

### Hooks

Global hook placements manage individual entries in Claude's `settings.json` and Codex's `hooks.json`; Cursor hooks and project hook placements are not supported yet. Ownership is the exact recorded entry bytes, event and matcher, so no tag is added to the config. A hook's edit location is its script file.

`Take over hooks` claims scanned entries in place, so existing hooks keep running during the action. It removes unmanaged entries without a script, and refuses entries whose script is not in the catalog yet. An owned entry drifts as `missing`, `changed`, `reformatted`, `duplicated` or `unreadable`. Codex asks you to trust new or moved hook entries again; myelin does not trust them on your behalf.

    ./myelin env take-over global --kind hook

### Plugins and project exclusion

Claude plugins are switched through members of `enabledPlugins`: Global placements own a member in `~/.claude/settings.json`, project placements one in each worktree's `.claude/settings.local.json`. Every other byte of those files is left as it is. Codex and Cursor plugins are not managed.

An item active in Global can be excluded from one project, for each tool that has a per-project switch: a Claude plugin gets `"<plugin>": false` in `enabledPlugins`, a Claude skill `"<skill>": "off"` in `skillOverrides`, and a Global Claude rule gets the path of its file in `claudeMdExcludes`. All three go into the project's `.claude/settings.local.json`. A tracked copy of that file is refused, and an untracked one is added to `.git/info/exclude`. `GET /api/capabilities` lists which switches exist.

    ./myelin env take-over global --kind plugin
    ./myelin env exclude plugin:NAME@MARKET /path/to/project
    ./myelin env unexclude plugin:NAME@MARKET /path/to/project --apply

### Memories

Memory placements manage Claude project memories: one file in the project's memory folder under `~/.claude/projects/<key>/memory/`, plus the line in `MEMORY.md` that links it. Claude keeps one memory folder per git repository, so all worktrees of a project share it. A memory file myelin does not own is never drift and is never removed, and hand-written index lines keep their bytes. Codex and Cursor memories are not supported.

`Take over memories` claims a project's scanned memory files and index lines in place and writes nothing. A session that writes a memory in the instant between myelin's recheck and its write can lose that write; the backup run keeps the previous bytes.

    ./myelin env take-over /path/to/project --kind memory                     # prints digest <hex>
    ./myelin env take-over /path/to/project --kind memory --apply --expect <hex>

### Hermes

A Global Hermes skill is copied into `~/.agents/hermes-skills`, the folder Hermes reads through `skills.external_dirs`. A project skill goes into `<workspace>/.hermes/skills`, which Hermes loads only in repos trusted with `hermes skills trust`. Hermes switches skills off per profile, not per folder, so a Hermes skill cannot be excluded from one project. Hermes hooks, memories and `SOUL.md` are not placed.

## Privacy

**Reads, read-only:** `~/.claude/projects` (plus archived copies unpacked to `<data>/archives/claude/<name>/projects`), `$CODEX_HOME` (default `~/.codex`), and every Hermes profile `state.db` under `$HERMES_HOME` (default `$XDG_DATA_HOME/hermes` if present, else `~/.hermes`).

**Writes:** its database at `$XDG_DATA_HOME/myelin/myelin.db` (default `~/.local/share/myelin/`), backups and profiles next to it, and the agent files you apply actions to.

**Sends:**
- A plain `myelin sweep` sends uncertain session pairs to TypeSafe JEV when it finds `TYPESAFE_API_KEY` in the environment or Hermes's `.env`. Each card may include the scope, branch, title, PR or issue references, up to four prompt excerpts, up to ten written file paths, tool names and the last reply. Text is shortened, not scrubbed for secrets or private information. Use `--no-judge` to keep the sweep local regardless of available keys; no key also means no JEV calls.
- `myelin env suggest` can send names and descriptions of untagged items, plus a `--scope` brief when supplied, to Claude Haiku through the local `claude` CLI. Use `--no-model` to skip this; then untagged items need tags in `$XDG_CONFIG_HOME/myelin/tags.tsv` before they can be suggested.
- `myelin env probe-locations --apply` and `env loaded-skills --apply` ask the Claude and Codex CLIs which skills they load. The prompts contain probe skill names or a request to list skill names; the CLIs may send those prompts and their responses to their model providers.

**Obsidian Vault connector (optional):** a Vault root lets Myelin assign a subject to sessions that worked inside that Vault or wrote files there, and link sessions that wrote the same note. Repository grouping, catalog scanning and agent file management do not depend on it. Set `--vault PATH` or `MYELIN_VAULT` to use any Vault. For compatibility with [hoard](https://github.com/Duro-Labs/hoard), Myelin also reads `HOARD_VAULT_ROOT` or `$XDG_CONFIG_HOME/hoard/config.env` (default `~/.config/hoard/config.env`) when no Myelin Vault root is set. With none of these, Vault grouping is off.

## License

[MIT](LICENSE)
