package inventory

import (
	"compress/gzip"
	"embed"
	"io"
	"io/fs"
)

//go:embed all:bin
var bin embed.FS

type Target struct {
	OS, Arch, Label string
}

var Targets = []Target{
	{"darwin", "arm64", "macOS (Apple Silicon)"},
	{"darwin", "amd64", "macOS (Intel)"},
	{"linux", "amd64", "Linux (x64)"},
	{"linux", "arm64", "Linux (ARM)"},
	{"windows", "amd64", "Windows (x64)"},
}

func (t Target) File() string {
	name := "agent-inventory-" + t.OS + "-" + t.Arch
	if t.OS == "windows" {
		name += ".exe"
	}
	return name
}

type Bundle struct{ FS fs.FS }

func Embedded() Bundle {
	sub, _ := fs.Sub(bin, "bin")
	return Bundle{FS: sub}
}

func (b Bundle) Has(t Target) bool {
	if b.FS == nil {
		return false
	}
	_, err := fs.Stat(b.FS, t.File()+".gz")
	return err == nil
}

func (b Bundle) Open(t Target) (io.ReadCloser, error) {
	f, err := b.FS.Open(t.File() + ".gz")
	if err != nil {
		return nil, err
	}
	z, err := gzip.NewReader(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	return readCloser{z, f}, nil
}

func Find(os, arch string) (Target, bool) {
	for _, t := range Targets {
		if t.OS == os && t.Arch == arch {
			return t, true
		}
	}
	return Target{}, false
}

type readCloser struct {
	*gzip.Reader
	f fs.File
}

func (r readCloser) Close() error {
	r.Reader.Close()
	return r.f.Close()
}
