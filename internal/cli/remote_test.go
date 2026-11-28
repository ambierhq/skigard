package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ambierhq/skigard/internal/core"
	"github.com/ambierhq/skigard/internal/safefs"
	"github.com/ambierhq/skigard/internal/source"
)

// serveRemote serves dir as the GitHub repository o/up (read afresh on every request) to
// every app the CLI builds during this test, and returns the source to add. A skill added
// from a local path has no upstream, so tests of update and forks use this.
func serveRemote(t *testing.T, dir string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/repos/o/up/commits/"):
			w.Write([]byte("1111111111111111111111111111111111111111"))
		case strings.HasPrefix(r.URL.Path, "/o/up/tar.gz/"):
			w.Write(tarDir(t, dir))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	prev := testAppHook
	testAppHook = func(a *core.App) {
		prev(a)
		a.Fetcher = &source.Fetcher{APIBase: srv.URL, CodeloadBase: srv.URL, Client: srv.Client(), Limits: safefs.DefaultLimits()}
	}
	t.Cleanup(func() { testAppHook = prev })
	return "github:o/up"
}

func tarDir(t *testing.T, dir string) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		tw.WriteHeader(&tar.Header{Name: "up-abc/" + filepath.ToSlash(rel), Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(b))})
		_, err = tw.Write(b)
		return err
	})
	if err != nil {
		t.Error(err)
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}
