package refs

import (
	"os"
	"slices"
	"testing"
)

func texts(ms []Mention, form string) []string {
	var out []string
	for _, m := range ms {
		if m.Form == form {
			out = append(out, m.Text)
		}
	}
	return out
}

func TestExtractForms(t *testing.T) {
	cases := []struct {
		name, body, form string
		want             []string
	}{
		{"slash", "Run /triage-findings next.", FormSlash, []string{"triage-findings"}},
		{"slash inside path", "Write to /pr-review/findings and ~/x/y", FormSlash, nil},
		{"slash after word char", "see a/b-c", FormSlash, nil},
		{"code", "Use `conventions-judgment` here and `go test ./...`", FormCode, []string{"conventions-judgment"}},
		{"named agent", "Dispatch the related-files-scanner agent.", FormNamed, []string{"related-files-scanner"}},
		{"named skill backticked", "Invoke the `create-pr` skill.", FormNamed, []string{"create-pr"}},
		{"named needs hyphen", "The agent runs. Specialist agents and the AI agent wait. Review skill.", FormNamed, nil},
		{"subagent_type", `Agent(subagent_type: "pr-description-writer")`, FormNamed, []string{"pr-description-writer"}},
		{"Skill call", `Skill("superpowers:brainstorming")`, FormNamed, []string{"superpowers:brainstorming"}},
		{"word", "then run create-pr on it", FormWord, []string{"create-pr"}},
		{"word needs hyphen", "then run review on it", FormWord, nil},
		{"word not inside path or url", "see references/review-posture.md and https://x.io/my-repo", FormWord, nil},
		{"path", "Run bin/monorepo/pr-fetch-artifacts.sh and read ~/.claude/rules/x.md", FormPath, []string{"bin/monorepo/pr-fetch-artifacts.sh", "~/.claude/rules/x.md"}},
		{"dot-slash path", "./bin/monorepo/publish.sh --dry-run", FormPath, []string{"./bin/monorepo/publish.sh"}},
		{"skill path", "Read .claude/skills/triage-findings/SKILL.md", FormPath, []string{".claude/skills/triage-findings/SKILL.md"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := texts(Extract([]File{{Path: "SKILL.md", Content: []byte(tc.body)}}), tc.form)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("%s mentions = %q, want %q", tc.form, got, tc.want)
			}
		})
	}
}

func TestExtractAgentFlagAndLine(t *testing.T) {
	ms := Extract([]File{{Path: "SKILL.md", Content: []byte("intro\n\nDispatch the scanner-x agent.\n")}})
	i := slices.IndexFunc(ms, func(m Mention) bool { return m.Form == FormNamed && m.Text == "scanner-x" })
	if i < 0 || !ms[i].Agent || ms[i].File != "SKILL.md" || ms[i].Line != 3 {
		t.Fatalf("mention = %+v", ms)
	}
}

func TestExtractDropsOwnFilesAndBinary(t *testing.T) {
	files := []File{
		{Path: "SKILL.md", Content: []byte("Run scripts/check.sh and bin/other.sh")},
		{Path: "scripts/check.sh", Content: []byte("#!/bin/sh\n")},
		{Path: "logo.png", Content: []byte{0x89, 'P', 0, 'N', 'G', ' ', 'b', 'i', 'n', '/', 'x', 'y'}},
	}
	if got := texts(Extract(files), FormPath); !slices.Equal(got, []string{"bin/other.sh"}) {
		t.Fatalf("paths = %q", got)
	}
}

func TestExtractDeduplicates(t *testing.T) {
	ms := Extract([]File{{Path: "a.md", Content: []byte("/x-y\n/x-y\n")}, {Path: "b.md", Content: []byte("/x-y")}})
	i := slices.IndexFunc(ms, func(m Mention) bool { return m.Form == FormSlash })
	if got := texts(ms, FormSlash); len(got) != 1 || ms[i].File != "a.md" || ms[i].Line != 1 {
		t.Fatalf("mentions = %+v", ms)
	}
}

func TestExtractReviewPRFixture(t *testing.T) {
	body, err := os.ReadFile("testdata/review-pr.md")
	if err != nil {
		t.Fatal(err)
	}
	ms := Extract([]File{{Path: "SKILL.md", Content: body}, {Path: "references/review-posture.md", Content: []byte("x")}})
	for _, want := range []struct{ form, text string }{
		{FormSlash, "triage-findings"},
		{FormPath, "./bin/monorepo/pr-publish-inline-review.sh"},
		{FormCode, "conventions-judgment"},
		{FormCode, "related-files-scanner"},
		{FormNamed, "related-files-scanner"},
	} {
		if !slices.ContainsFunc(ms, func(m Mention) bool { return m.Form == want.form && m.Text == want.text }) {
			t.Errorf("missing %s %s", want.form, want.text)
		}
	}
	if slices.ContainsFunc(ms, func(m Mention) bool { return m.Text == "references/review-posture.md" }) {
		t.Error("own reference file reported")
	}
}
