package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fernandoduro/myelin/internal/model"
)

const mainLog = `{"type":"user","sessionId":"s1","cwd":"/work/repo","gitBranch":"feat/x","timestamp":"2026-11-01T10:00:00Z","uuid":"u1","parentUuid":"prev-leaf","message":{"role":"user","content":"<pasted_content id=\"a\">Fix the payout bug in Duro-Labs/demo#7</pasted_content>"}}
{"type":"user","sessionId":"s1","timestamp":"2026-11-01T10:00:01Z","isMeta":true,"uuid":"u2","parentUuid":"u1","message":{"role":"user","content":"<local-command-caveat>x</local-command-caveat>"}}
{"type":"assistant","sessionId":"s1","timestamp":"2026-11-01T10:00:05Z","requestId":"r1","uuid":"u3","parentUuid":"u1","message":{"model":"claude-opus-5-5","content":[{"type":"thinking","thinking":"..."}],"usage":{"input_tokens":2,"output_tokens":10,"cache_read_input_tokens":100,"cache_creation_input_tokens":50}}}
{"type":"assistant","sessionId":"s1","timestamp":"2026-11-01T10:00:06Z","requestId":"r1","uuid":"u4","parentUuid":"u3","message":{"model":"claude-opus-5-5","content":[{"type":"tool_use","name":"Write","input":{"file_path":"/work/repo/a.go","content":"x"}}],"usage":{"input_tokens":2,"output_tokens":10,"cache_read_input_tokens":100,"cache_creation_input_tokens":50}}}
{"type":"assistant","sessionId":"s1","timestamp":"2026-11-01T10:01:00Z","requestId":"r2","uuid":"u5","parentUuid":"u4","message":{"model":"claude-opus-5-5","content":[{"type":"tool_use","name":"Bash","input":{"command":"offload \"sort the list\""}},{"type":"text","text":"Opened https://github.com/Duro-Labs/demo/pull/8"}],"usage":{"input_tokens":1,"output_tokens":5,"cache_read_input_tokens":200,"cache_creation_input_tokens":0}}}
{"type":"pr-link","sessionId":"s1","prNumber":8,"prRepository":"Duro-Labs/demo","timestamp":"2026-11-01T10:02:00Z"}
{"type":"ai-title","aiTitle":"Payout bug fix","sessionId":"s1"}
{"type":"last-prompt","lastPrompt":"x","leafUuid":"u5","sessionId":"s1"}
not json
`

const subLog = `{"type":"user","sessionId":"s1","agentId":"abc","isSidechain":true,"cwd":"/work/repo","timestamp":"2026-11-01T10:00:30Z","uuid":"x1","parentUuid":null,"message":{"role":"user","content":"Review a.go"}}
{"type":"assistant","sessionId":"s1","agentId":"abc","timestamp":"2026-11-01T10:00:40Z","requestId":"r9","uuid":"x2","parentUuid":"x1","message":{"model":"claude-sonnet-5-5","content":[{"type":"text","text":"Looks fine."}],"usage":{"input_tokens":3,"output_tokens":4,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}
`

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseMainSession(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "-work-repo", "s1.jsonl")
	write(t, p, mainLog)
	s, skipped, err := ParseFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "claude:s1" || s.ParentID != "" || s.Provider != "claude" {
		t.Fatalf("ids: %+v", s)
	}
	if skipped != 1 {
		t.Errorf("skipped = %d, want 1", skipped)
	}
	if s.Cwd != "/work/repo" || s.Branch != "feat/x" || s.Title != "Payout bug fix" {
		t.Errorf("meta: cwd=%q branch=%q title=%q", s.Cwd, s.Branch, s.Title)
	}
	if len(s.Prompts) != 1 || !strings.HasPrefix(s.Prompts[0], "Fix the payout bug") {
		t.Errorf("prompts = %q", s.Prompts)
	}
	if len(s.Usage) != 1 {
		t.Fatalf("usage rows = %d", len(s.Usage))
	}
	u := s.Usage[0]
	if u.Calls != 2 || u.Input != 3 || u.Output != 15 || u.CacheRead != 300 || u.CacheWrite != 50 {
		t.Errorf("usage (r1 counted once) = %+v", u)
	}
	if len(s.FilesWritten) != 1 || s.FilesWritten[0] != "/work/repo/a.go" {
		t.Errorf("files = %v", s.FilesWritten)
	}
	if len(s.Launches) != 1 {
		t.Errorf("launches = %v", s.Launches)
	}
	if strings.Join(s.Refs, ",") != "duro-labs/demo#7,duro-labs/demo#8" {
		t.Errorf("refs = %v", s.Refs)
	}
	if s.HeadParentUUID != "prev-leaf" || len(s.LeafUUIDs) != 1 || s.LeafUUIDs[0] != "u5" {
		t.Errorf("uuids head=%q leaves=%v", s.HeadParentUUID, s.LeafUUIDs)
	}
	if s.Tools["Bash"] != 1 || s.Tools["Write"] != 1 {
		t.Errorf("tools = %v", s.Tools)
	}
}

func TestParseSubagentAndDiscover(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "-work-repo", "s1.jsonl"), mainLog)
	sub := filepath.Join(dir, "-work-repo", "s1", "subagents", "agent-abc.jsonl")
	write(t, sub, subLog)
	write(t, filepath.Join(dir, "-work-repo", "s1", "subagents", "agent-abc.meta.json"), "{}")
	s, _, err := ParseFile(sub)
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "claude:s1/agent-abc" || s.ParentID != "claude:s1" || s.HeadParentUUID != "" {
		t.Fatalf("subagent ids: %+v", s)
	}
	if s.TotalTokens() != 7 || s.Usage[0].Model != "claude-sonnet-5-5" {
		t.Errorf("subagent usage = %+v", s.Usage)
	}
	files, err := Discover(dir)
	if err != nil || len(files) != 2 {
		t.Fatalf("Discover = %v, %v", files, err)
	}
	if none, err := Discover(filepath.Join(dir, "missing")); err != nil || len(none) != 0 {
		t.Fatalf("missing dir: %v %v", none, err)
	}
}

const loadsLog = `{"type":"attachment","sessionId":"s3","cwd":"/work/repo","timestamp":"2026-11-03T10:00:00Z","uuid":"a1","parentUuid":null,"attachment":{"type":"skill_listing","isInitial":true,"names":["code-review","release-notes"],"content":"- code-review: Review a diff\n"}}
{"type":"attachment","sessionId":"s3","timestamp":"2026-11-03T10:00:00Z","uuid":"a2","parentUuid":"a1","attachment":{"type":"instructions","files":[{"path":"/work/repo/CLAUDE.md","type":"Project","content":"Run make test.\n"},{"path":"/home/u/.claude/projects/x/memory/MEMORY.md","type":"AutoMem","content":"- [a](a.md)\n"}]}}
{"type":"assistant","sessionId":"s3","timestamp":"2026-11-03T10:00:05Z","requestId":"r1","uuid":"a3","parentUuid":"a2","message":{"model":"claude-opus-5-5","content":[{"type":"tool_use","name":"Skill","input":{"skill":"code-review"}}],"usage":{"input_tokens":1,"output_tokens":1,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}
{"type":"user","sessionId":"s3","timestamp":"2026-11-03T10:00:09Z","uuid":"a4","parentUuid":"a3","message":{"role":"user","content":"<command-message>release-notes</command-message>\n<command-name>/release-notes</command-name>\n<command-args>v2</command-args>"}}
`

func TestParseRecordsLoadedAndUsedItems(t *testing.T) {
	p := filepath.Join(t.TempDir(), "-work-repo", "s3.jsonl")
	write(t, p, loadsLog)
	s, _, err := ParseFile(p)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]model.Load{}
	for _, l := range s.Loads {
		got[l.Kind+" "+l.Name] = l
	}
	if l := got["skill code-review"]; l.Chars != len("- code-review: Review a diff") || l.Uses != 1 {
		t.Errorf("code-review = %+v", l)
	}
	if l, ok := got["skill release-notes"]; !ok || l.Chars != 0 || l.Uses != 1 {
		t.Errorf("a listed name without text, run as /release-notes = %+v %v", l, ok)
	}
	if l := got["rule /work/repo/CLAUDE.md"]; l.Chars != len("Run make test.\n") {
		t.Errorf("CLAUDE.md = %+v", l)
	}
	if len(got) != 3 {
		t.Errorf("loads = %+v (the memory index must not count as a rule)", s.Loads)
	}
}

const effortLog = `{"type":"api-request","sessionId":"s4","timestamp":"2026-12-09T10:00:00Z","params":{"model":"claude-sonnet-5-5","output_config":{"effort":"high"}}}
{"type":"assistant","sessionId":"s4","timestamp":"2026-12-09T10:00:01Z","requestId":"r1","uuid":"e1","perTurnEffort":"low","effort":"low","message":{"model":"claude-sonnet-5-5","content":[],"usage":{"input_tokens":1,"output_tokens":1,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}
{"type":"assistant","sessionId":"s4","timestamp":"2026-12-09T10:00:02Z","requestId":"r2","uuid":"e2","effort":"xhigh","message":{"model":"claude-sonnet-5-5","content":[],"usage":{"input_tokens":2,"output_tokens":1,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}
{"type":"api-request","sessionId":"s4","timestamp":"2026-12-09T10:00:03Z","params":{"model":"claude-sonnet-5-5","output_config":{"effort":"max"}}}
{"type":"assistant","sessionId":"s4","timestamp":"2026-12-09T10:00:03Z","requestId":"r2","uuid":"e2b","message":{"model":"claude-sonnet-5-5","content":[],"usage":{"input_tokens":2,"output_tokens":1,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}
{"type":"assistant","sessionId":"s4","timestamp":"2026-12-09T10:00:04Z","requestId":"r3","uuid":"e3","message":{"model":"claude-sonnet-5-5","content":[],"usage":{"input_tokens":3,"output_tokens":1,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}
{"type":"assistant","sessionId":"s4","timestamp":"2026-12-09T10:00:05Z","requestId":"r3","uuid":"e4","perTurnEffort":"medium","message":{"model":"claude-sonnet-5-5","content":[],"usage":{"input_tokens":3,"output_tokens":1,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}
`

func TestParseSplitsUsageByEffort(t *testing.T) {
	p := filepath.Join(t.TempDir(), "-work-repo", "s4.jsonl")
	write(t, p, effortLog)
	s, _, err := ParseFile(p)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, u := range s.Usage {
		got[u.Model+"/"+u.Effort] = u.Input
	}
	want := map[string]int64{"claude-sonnet-5-5/low": 1, "claude-sonnet-5-5/xhigh": 2, "claude-sonnet-5-5/medium": 3}
	if len(got) != len(want) {
		t.Fatalf("usage = %+v, want %v", s.Usage, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s input = %d, want %d (all: %v)", k, got[k], v, got)
		}
	}
}

func TestParseFallsBackToTheRequestEffort(t *testing.T) {
	log := `{"type":"api-request","sessionId":"s5","timestamp":"2026-12-09T10:00:00Z","params":{"model":"claude-haiku-5-5","output_config":{"effort":"low"}}}
{"type":"assistant","sessionId":"s5","timestamp":"2026-12-09T10:00:01Z","requestId":"r1","uuid":"f1","message":{"model":"claude-haiku-5-5","content":[],"usage":{"input_tokens":1,"output_tokens":1,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}
`
	p := filepath.Join(t.TempDir(), "-work-repo", "s5.jsonl")
	write(t, p, log)
	s, _, err := ParseFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Usage) != 1 || s.Usage[0].Effort != "low" {
		t.Errorf("usage = %+v, want effort low from the api-request record", s.Usage)
	}
}

func TestParseLeavesEffortEmptyWhenUnrecorded(t *testing.T) {
	p := filepath.Join(t.TempDir(), "-work-repo", "s1.jsonl")
	write(t, p, mainLog)
	s, _, err := ParseFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Usage) != 1 || s.Usage[0].Effort != "" {
		t.Errorf("usage = %+v, want one row with empty effort", s.Usage)
	}
}
