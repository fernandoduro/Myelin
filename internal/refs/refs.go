package refs

import (
	"bytes"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	FormSlash = "slash"
	FormCode  = "code"
	FormNamed = "named"
	FormWord  = "word"
	FormPath  = "path"
)

type File struct {
	Path    string
	Content []byte
}

type Mention struct {
	Form, Text string
	Agent      bool
	File       string
	Line       int
}

const (
	openers     = " \t\n([`\"'"
	nameOpeners = " \t\n([\"'"
)

var (
	slashRe = regexp.MustCompile(`/([a-z0-9][a-z0-9:_-]*[a-z0-9])`)
	codeRe  = regexp.MustCompile("`([^`\\s/]+)`")
	namedRe = regexp.MustCompile("`?([a-z0-9]+(?:[-:][a-z0-9_]+)+)`?\\s+([Ss]kill|[Aa]gent|[Ss]ubagent)s?\\b")
	typeRe  = regexp.MustCompile(`subagent_type\s*[:=]\s*["']([^"']+)["']`)
	callRe  = regexp.MustCompile(`Skill\(\s*["']?([a-z0-9][a-z0-9:_-]*)`)
	wordRe  = regexp.MustCompile(`[a-z0-9]+(?:-[a-z0-9]+)+`)
	pathRe  = regexp.MustCompile(`(?:\./)?(?:~/|\.claude/|bin/|scripts/|skills/)[A-Za-z0-9._/-]*[A-Za-z0-9_-]`)
)

func Extract(files []File) []Mention {
	own := map[string]bool{}
	for _, f := range files {
		own[f.Path] = true
	}
	seen := map[[2]string]int{}
	var out []Mention
	for _, f := range files {
		if !utf8.Valid(f.Content) || bytes.IndexByte(f.Content, 0) >= 0 {
			continue
		}
		s := string(f.Content)
		add := func(form, text string, agent bool, at int) {
			k := [2]string{form, text}
			if i, ok := seen[k]; ok {
				out[i].Agent = out[i].Agent || agent
				return
			}
			seen[k] = len(out)
			out = append(out, Mention{Form: form, Text: text, Agent: agent, File: f.Path, Line: strings.Count(s[:at], "\n") + 1})
		}
		for _, m := range slashRe.FindAllStringSubmatchIndex(s, -1) {
			if before(s, m[0], openers) && !(m[1] < len(s) && s[m[1]] == '/') {
				add(FormSlash, s[m[2]:m[3]], false, m[0])
			}
		}
		for _, m := range codeRe.FindAllStringSubmatchIndex(s, -1) {
			add(FormCode, s[m[2]:m[3]], false, m[0])
		}
		for _, m := range namedRe.FindAllStringSubmatchIndex(s, -1) {
			if before(s, m[0], nameOpeners) {
				add(FormNamed, s[m[2]:m[3]], !strings.EqualFold(s[m[4]:m[5]], "skill"), m[0])
			}
		}
		for _, m := range typeRe.FindAllStringSubmatchIndex(s, -1) {
			add(FormNamed, s[m[2]:m[3]], true, m[0])
		}
		for _, m := range callRe.FindAllStringSubmatchIndex(s, -1) {
			add(FormNamed, s[m[2]:m[3]], false, m[0])
		}
		for _, m := range wordRe.FindAllStringIndex(s, -1) {
			if wordBoundary(s, m[0], m[1]) {
				add(FormWord, s[m[0]:m[1]], false, m[0])
			}
		}
		for _, m := range pathRe.FindAllStringIndex(s, -1) {
			text := s[m[0]:m[1]]
			if before(s, m[0], openers) && !ownPath(own, text) {
				add(FormPath, text, false, m[0])
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Form != out[j].Form {
			return out[i].Form < out[j].Form
		}
		return out[i].Text < out[j].Text
	})
	return out
}

func before(s string, i int, allowed string) bool {
	return i == 0 || strings.IndexByte(allowed, s[i-1]) >= 0
}

func wordBoundary(s string, start, end int) bool {
	if start > 0 {
		if c := s[start-1]; strings.IndexByte("/.-_@:~`", c) >= 0 || c >= 'A' && c <= 'Z' {
			return false
		}
	}
	if end < len(s) && strings.IndexByte("/-_@:", s[end]) >= 0 {
		return false
	}
	return !(end+1 < len(s) && s[end] == '.' && isAlnum(s[end+1]))
}

func isAlnum(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'
}

func ownPath(own map[string]bool, text string) bool {
	p := strings.TrimSuffix(strings.TrimPrefix(text, "./"), "/")
	for path := range own {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}
