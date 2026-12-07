package web

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/inventory"
)

func gz(t *testing.T, body string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	z.Write([]byte(body))
	z.Close()
	return b.Bytes()
}

func serve(s *Server, method, url, body string, origin string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Host = "127.0.0.1:7790"
	if method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	return w
}

func TestInventoryDownloadsOnlyWhatTheBuildHolds(t *testing.T) {
	s := &Server{Inventory: inventory.Bundle{FS: fstest.MapFS{"agent-inventory-darwin-arm64.gz": {Data: gz(t, "mac binary")}}}}
	var targets []api.InventoryTarget
	if err := json.Unmarshal(serve(s, "GET", "/api/inventory/targets", "", "").Body.Bytes(), &targets); err != nil {
		t.Fatal(err)
	}
	available := map[string]bool{}
	for _, target := range targets {
		available[target.File] = target.Available
	}
	if len(targets) != len(inventory.Targets) || !available["agent-inventory-darwin-arm64"] || available["agent-inventory-windows-amd64.exe"] {
		t.Fatalf("targets = %+v", targets)
	}
	w := serve(s, "GET", "/api/inventory/darwin/arm64", "", "")
	if w.Code != 200 || w.Body.String() != "mac binary" || !strings.Contains(w.Header().Get("Content-Disposition"), `filename="agent-inventory-darwin-arm64"`) {
		t.Fatalf("download: %d %q %q", w.Code, w.Body.String(), w.Header().Get("Content-Disposition"))
	}
	for _, url := range []string{"/api/inventory/windows/amd64", "/api/inventory/plan9/386"} {
		if w := serve(s, "GET", url, "", ""); w.Code != 404 {
			t.Fatalf("%s: %d", url, w.Code)
		}
	}
	if (inventory.Bundle{}).Has(inventory.Targets[0]) {
		t.Fatal("an empty bundle claims a download")
	}
}

func TestImportUploadAddsOneSourcePerFileName(t *testing.T) {
	s, _, _, _ := envServer(t)
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "e2e", "teammate.json"))
	if err != nil {
		t.Fatal(err)
	}
	var first, again api.ScanResult
	w := serve(s, "POST", "/api/catalog/import?name=teammate.json", string(body), "")
	if err := json.Unmarshal(w.Body.Bytes(), &first); err != nil || w.Code != 200 || first.SourceID == 0 || first.Listed == 0 || first.Ingested == 0 {
		t.Fatalf("import: %d %s", w.Code, w.Body.String())
	}
	w = serve(s, "POST", "/api/catalog/import?name=../teammate.json", string(body), "")
	if err := json.Unmarshal(w.Body.Bytes(), &again); err != nil || again.SourceID != first.SourceID || again.NewItems != 0 || again.NewVersions != 0 {
		t.Fatalf("re-import: %d %s", w.Code, w.Body.String())
	}
	if w := serve(s, "POST", "/api/catalog/import?name=x.json", `{"schema":"something-else"}`, ""); w.Code != 400 {
		t.Fatalf("wrong schema: %d %s", w.Code, w.Body.String())
	}
	if w := serve(s, "POST", "/api/catalog/import?name=x.json", `not json`, ""); w.Code != 400 {
		t.Fatalf("not json: %d", w.Code)
	}
	if w := serve(s, "POST", "/api/catalog/import?name=x.json", string(body), "https://evil.example"); w.Code != 403 {
		t.Fatalf("foreign origin: %d", w.Code)
	}
}

func TestScanRunsUnderTheActionLock(t *testing.T) {
	s, _, _, _ := envServer(t)
	if w := serve(s, "POST", "/api/catalog/scan", `{}`, ""); w.Code != 503 {
		t.Fatalf("no scanner: %d", w.Code)
	}
	var got api.ScanRequest
	s.ScanMachine = func(req api.ScanRequest) ([]api.ScanResult, error) {
		got = req
		fh, err := os.OpenFile(filepath.Join(filepath.Dir(s.Env.Backups.Root), "actions.lock"), os.O_RDWR, 0)
		if err != nil {
			return nil, err
		}
		defer fh.Close()
		if syscall.Flock(int(fh.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
			return nil, errors.New("action lock was free during the scan")
		}
		return []api.ScanResult{{SourceID: 7, Label: "this machine", Listed: 3}}, nil
	}
	w := serve(s, "POST", "/api/catalog/scan", `{"ScanRoot":"/repos"}`, "")
	var out []api.ScanResult
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != 200 || got.ScanRoot != "/repos" || len(out) != 1 || out[0].SourceID != 7 {
		t.Fatalf("scan: %d %s", w.Code, w.Body.String())
	}
	if w := serve(s, "POST", "/api/catalog/scan", `{"Extra":1}`, ""); w.Code != 400 {
		t.Fatalf("unknown field: %d", w.Code)
	}
}
