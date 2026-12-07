package envfs

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

var (
	ErrBlockRefused = errors.New("marked blocks refused")
	ErrBlockMissing = errors.New("no block with that key")
)

const (
	itemStartPrefix = "<!-- myelin:item "
	itemStartSuffix = " -->"
	itemEnd         = "<!-- /myelin:item -->"

	legacyItemStartPrefix = "<!-- appraisal:item "
	legacyItemEnd         = "<!-- /appraisal:item -->"
)

var itemMarkerStems = []string{"<!-- myelin:item", "<!-- /myelin:item", "<!-- appraisal:item", "<!-- /appraisal:item"}

// HasBlockMarker reports whether b holds a current or legacy (appraisal) item marker.
func HasBlockMarker(b []byte) bool {
	for _, stem := range itemMarkerStems {
		if bytes.Contains(b, []byte(stem)) {
			return true
		}
	}
	return false
}

func itemStart(text string) (key, end string, ok bool) {
	for _, m := range [][2]string{{itemStartPrefix, itemEnd}, {legacyItemStartPrefix, legacyItemEnd}} {
		if strings.HasPrefix(text, m[0]) && strings.HasSuffix(text, itemStartSuffix) && len(text) > len(m[0])+len(itemStartSuffix)-1 {
			return text[len(m[0]) : len(text)-len(itemStartSuffix)], m[1], true
		}
	}
	return "", "", false
}

type Block struct {
	Key                            string
	Start, BodyStart, BodyEnd, End int
}

type MarkdownDoc struct {
	Blocks       []Block
	EOL          string
	FinalNewline bool
}

func (d MarkdownDoc) Find(key string) (Block, bool) {
	for _, b := range d.Blocks {
		if b.Key == key {
			return b, true
		}
	}
	return Block{}, false
}

func ValidBlockKey(key string) bool {
	return key != "" && key == strings.TrimSpace(key) && !strings.Contains(key, "--") && !strings.ContainsAny(key, ">\r\n")
}

func refused(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrBlockRefused, fmt.Sprintf(format, args...))
}

func ParseBlocks(b []byte) (MarkdownDoc, error) {
	doc := MarkdownDoc{EOL: "\n", FinalNewline: len(b) == 0 || bytes.HasSuffix(b, []byte("\n"))}
	if !utf8.Valid(b) {
		return doc, refused("not valid UTF-8")
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return doc, refused("holds a NUL byte")
	}
	crlf := bytes.Count(b, []byte("\r\n"))
	lf := bytes.Count(b, []byte("\n"))
	switch {
	case crlf > 0 && crlf != lf:
		return doc, refused("mixes LF and CRLF line endings")
	case crlf > 0:
		doc.EOL = "\r\n"
	}
	seen := map[string]bool{}
	open := -1
	var cur Block
	curEnd := ""
	pos := 0
	for n, line := range bytes.SplitAfter(b, []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		text := strings.TrimSuffix(strings.TrimSuffix(string(line), "\n"), "\r")
		lineNo := n + 1
		switch {
		case isItemStart(text):
			key, end, _ := itemStart(text)
			if !ValidBlockKey(key) {
				return doc, refused("line %d: invalid block key %q", lineNo, key)
			}
			if open >= 0 {
				return doc, refused("line %d: block %q opens inside block %q", lineNo, key, cur.Key)
			}
			if seen[key] {
				return doc, refused("line %d: block %q appears twice", lineNo, key)
			}
			seen[key] = true
			open = lineNo
			curEnd = end
			cur = Block{Key: key, Start: pos, BodyStart: pos + len(line)}
		case text == itemEnd || text == legacyItemEnd:
			if open < 0 {
				return doc, refused("line %d: block end without a start", lineNo)
			}
			if text != curEnd {
				return doc, refused("line %d: block %q closes with a different marker", lineNo, cur.Key)
			}
			cur.BodyEnd, cur.End = pos, pos+len(line)
			doc.Blocks = append(doc.Blocks, cur)
			open = -1
		case HasBlockMarker([]byte(text)):
			return doc, refused("line %d: malformed block marker", lineNo)
		}
		pos += len(line)
	}
	if open >= 0 {
		return doc, refused("line %d: block %q is never closed", open, cur.Key)
	}
	return doc, nil
}

func RenderBlock(key string, body []byte, eol string) ([]byte, error) {
	if !ValidBlockKey(key) {
		return nil, refused("invalid block key %q", key)
	}
	text := strings.ReplaceAll(string(body), "\r\n", "\n")
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	for _, line := range strings.Split(text, "\n") {
		if HasBlockMarker([]byte(line)) {
			return nil, refused("body of %q holds a block marker line", key)
		}
	}
	out := itemStartPrefix + key + itemStartSuffix + "\n" + text + itemEnd + "\n"
	if eol == "\r\n" {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	return []byte(out), nil
}

func BlockBody(block []byte) []byte {
	doc, err := ParseBlocks(block)
	if err != nil || len(doc.Blocks) != 1 {
		return nil
	}
	b := doc.Blocks[0]
	return []byte(strings.ReplaceAll(string(block[b.BodyStart:b.BodyEnd]), "\r\n", "\n"))
}

func splice(b []byte, i, j int, insert []byte) []byte {
	out := make([]byte, 0, len(b)-(j-i)+len(insert))
	out = append(out, b[:i]...)
	out = append(out, insert...)
	return append(out, b[j:]...)
}

func reparse(out []byte) ([]byte, error) {
	if _, err := ParseBlocks(out); err != nil {
		return nil, err
	}
	return out, nil
}

func InsertBlock(b, block []byte, beforeKey string) ([]byte, bool, error) {
	doc, err := ParseBlocks(b)
	if err != nil {
		return nil, false, err
	}
	if beforeKey != "" {
		at, ok := doc.Find(beforeKey)
		if !ok {
			return nil, false, fmt.Errorf("%w: %q", ErrBlockMissing, beforeKey)
		}
		out, err := reparse(splice(b, at.Start, at.Start, block))
		return out, false, err
	}
	added := len(b) > 0 && !doc.FinalNewline
	out := append([]byte{}, b...)
	if added {
		out = append(out, doc.EOL...)
	}
	out, err = reparse(append(out, block...))
	return out, added, err
}

func RemoveBlock(b []byte, key string, addedEOL bool) ([]byte, error) {
	doc, err := ParseBlocks(b)
	if err != nil {
		return nil, err
	}
	at, ok := doc.Find(key)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrBlockMissing, key)
	}
	out := splice(b, at.Start, at.End, nil)
	if addedEOL && at.End == len(b) && bytes.HasSuffix(out, []byte(doc.EOL)) {
		out = out[:len(out)-len(doc.EOL)]
	}
	return reparse(out)
}

func ReplaceBlock(b []byte, key string, block []byte) ([]byte, error) {
	doc, err := ParseBlocks(b)
	if err != nil {
		return nil, err
	}
	at, ok := doc.Find(key)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrBlockMissing, key)
	}
	nd, err := ParseBlocks(block)
	if err != nil {
		return nil, err
	}
	if len(nd.Blocks) != 1 || nd.Blocks[0].Key != key || nd.Blocks[0].Start != 0 || nd.Blocks[0].End != len(block) {
		return nil, refused("replacement is not one block %q", key)
	}
	return reparse(splice(b, at.Start, at.End, block))
}

func WrapSpan(b []byte, start, end int, key string) ([]byte, error) {
	doc, err := ParseBlocks(b)
	if err != nil {
		return nil, err
	}
	if !ValidBlockKey(key) {
		return nil, refused("invalid block key %q", key)
	}
	if start < 0 || end > len(b) || start >= end {
		return nil, refused("span %d..%d is outside the file", start, end)
	}
	if start > 0 && b[start-1] != '\n' {
		return nil, refused("span does not start at a line start")
	}
	if b[end-1] != '\n' {
		return nil, refused("span does not end with a line end")
	}
	for _, blk := range doc.Blocks {
		if start < blk.End && end > blk.Start {
			return nil, refused("span overlaps block %q", blk.Key)
		}
	}
	open := []byte(itemStartPrefix + key + itemStartSuffix + doc.EOL)
	close := []byte(itemEnd + doc.EOL)
	out := splice(b, end, end, close)
	return reparse(splice(out, start, start, open))
}

func isItemStart(text string) bool {
	_, _, ok := itemStart(text)
	return ok
}
