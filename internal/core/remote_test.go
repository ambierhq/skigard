package core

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

	"github.com/ambierhq/skigard/internal/safefs"
	"github.com/ambierhq/skigard/internal/source"
)

// remoteSource serves dir as the GitHub repository o/up, read afresh on every request, and
// points a's fetcher at it. It returns the source to add. A skill added from a local path
// is an original with no upstream, so tests of update, forks and merges use this instead.
func remoteSource(t *testing.T, a *App, dir string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/repos/o/up/commits/"):
			w.Write([]byte("1111111111111111111111111111111111111111"))
		case strings.HasPrefix(r.URL.Path, "/o/up/tar.gz/"):
			w.Write(tarDir(t, dir, "up-abc"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	a.Fetcher = &source.Fetcher{APIBase: srv.URL, CodeloadBase: srv.URL, Client: srv.Client(), Limits: safefs.DefaultLimits()}
	return "github:o/up"
}

// tarDir is a gzipped tarball of the regular files under dir, below prefix, with their modes.
func tarDir(t *testing.T, dir, prefix string) []byte {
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
		fi, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		tw.WriteHeader(&tar.Header{Name: prefix + "/" + filepath.ToSlash(rel), Typeflag: tar.TypeReg, Mode: int64(fi.Mode().Perm()), Size: int64(len(b))})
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
