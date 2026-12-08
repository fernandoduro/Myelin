// Package loads reads which skills and rules a session's context carried.
package loads

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/fernandoduro/myelin/internal/envfs"
	"github.com/fernandoduro/myelin/internal/ingest"
	"github.com/fernandoduro/myelin/internal/model"
)

var listingEntry = regexp.MustCompile(`(?m)^- (\S+?)(?: \([^)\n]*\))?: `)

// Listing returns each skill in a skill listing ("- name: description" entries) with the length of its entry,
// which runs to the next entry or heading.
func Listing(text string) map[string]int {
	out := map[string]int{}
	ms := listingEntry.FindAllStringSubmatchIndex(text, -1)
	for i, m := range ms {
		end := len(text)
		if i+1 < len(ms) {
			end = ms[i+1][0]
		} else if h := strings.Index(text[m[0]:], "\n#"); h >= 0 {
			end = m[0] + h
		}
		name := text[m[2]:m[3]]
		out[name] = max(out[name], len(strings.TrimRight(text[m[0]:end], "\r\n")))
	}
	return out
}

// Offer records a skill listing on the session.
func Offer(s *model.Session, listing string) {
	for name, chars := range Listing(listing) {
		s.Offer(model.LoadSkill, name, chars)
	}
}

// OfferRules records an instruction file the session loaded: each item block by its key, each section of a
// RULES.md by its rule key, and the remaining text by the file's path.
func OfferRules(s *model.Session, path, text string) {
	doc, err := envfs.ParseBlocks([]byte(text))
	if err != nil || len(doc.Blocks) == 0 {
		offerFile(s, path, text)
		return
	}
	rest := len(text)
	for _, b := range doc.Blocks {
		s.Offer(model.LoadRule, b.Key, b.End-b.Start)
		rest -= b.End - b.Start
	}
	if len(strings.TrimSpace(outside(text, doc.Blocks))) > 0 {
		s.Offer(model.LoadRule, path, rest)
	}
}

func offerFile(s *model.Session, path, text string) {
	if filepath.Base(path) == "RULES.md" {
		rest := len(text)
		for _, k := range ingest.RuleKeys("RULES.md", []byte(text), 0) {
			s.Offer(model.LoadRule, k.Key, len(k.File.Content))
			rest -= len(k.File.Content)
		}
		if rest < len(text) {
			if rest > 0 && strings.TrimSpace(text[:rest]) != "" {
				s.Offer(model.LoadRule, path, rest)
			}
			return
		}
	}
	s.Offer(model.LoadRule, path, len(text))
}

func outside(text string, blocks []envfs.Block) string {
	var b strings.Builder
	pos := 0
	for _, bl := range blocks {
		b.WriteString(text[pos:bl.Start])
		pos = bl.End
	}
	b.WriteString(text[pos:])
	return b.String()
}

// skillRead matches a SKILL.md opened by a read command in the same shell segment; listing, searching or
// writing the file is not a use.
var skillRead = regexp.MustCompile(`\b(?:cat|head|tail|less|bat|nl|sed)\b[^|;&>\n]*?([A-Za-z0-9_][A-Za-z0-9._-]*)/SKILL\.md`)

var listingFile = regexp.MustCompile(`(?m)^- (\S+?)(?: \([^)\n]*\))?: .*\(file: [^)\n]*?([A-Za-z0-9_][A-Za-z0-9._-]*)/SKILL\.md\)`)

// ListingFolders maps the folder of each listed skill's SKILL.md to the name it is listed under.
func ListingFolders(text string) map[string]string {
	out := map[string]string{}
	for _, m := range listingFile.FindAllStringSubmatch(text, -1) {
		out[m[2]] = m[1]
	}
	return out
}

// SkillReads returns the skill names whose SKILL.md a command or tool input reads.
func SkillReads(text string) []string {
	var out []string
	for _, m := range skillRead.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1])
	}
	return out
}
