package ingest

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"

	"github.com/fernandoduro/myelin/agent-inventory/scan"
	"github.com/fernandoduro/myelin/internal/catalog"
)

var ErrBadFolder = errors.New("not a folder")

// AddWorkspace registers a folder as a project workspace, the way a scan would: a folder inside a git
// checkout registers the checkout, keyed by its origin remote.
func AddWorkspace(c *catalog.Catalog, dir string) (int64, error) {
	if !filepath.IsAbs(dir) {
		return 0, fmt.Errorf("%w: %q is not an absolute path", ErrBadFolder, dir)
	}
	dir = filepath.Clean(dir)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return 0, fmt.Errorf("%w: %q does not exist or is not a folder", ErrBadFolder, dir)
	}
	root, remote := dir, ""
	if checkoutRoot, common, ok := scan.Checkout(filepath.Join(dir, "_")); ok {
		root, remote = checkoutRoot, scan.OriginRemote(common)
	}
	name := filepath.Base(root)
	if remote != "" {
		name = path.Base(remote)
	}
	return c.PutWorkspace(catalog.Workspace{Path: root, Remote: remote, Name: name})
}
