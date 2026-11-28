package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ambierhq/skigard/internal/store"
)

// An skm origin of type "local" is a local original whether its path is absolute or relative:
// no path goes into the lock, and it is never an updateable upstream.
func TestMigrateSkmLocalOriginsAndRemoteStaysRemote(t *testing.T) {
	repo := t.TempDir()
	type origin struct{ typ, location, spec, subpath string }
	origins := map[string]origin{
		"gamma":   {typ: "local", location: "mine/gamma", spec: "mine/gamma"},
		"delta":   {typ: "local", location: "/nonexistent/mine/delta", spec: "/nonexistent/mine/delta"},
		"epsilon": {typ: "git", location: "https://github.com/o/e.git", spec: "github:o/e", subpath: "epsilon"},
	}
	os.MkdirAll(filepath.Join(repo, ".review"), 0o755)
	for name, o := range origins {
		dir := filepath.Join(repo, "skills", name)
		os.MkdirAll(dir, 0o755)
		os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(name+"\n"), 0o644)
		h, err := skmHash(dir)
		if err != nil {
			t.Fatal(err)
		}
		rec := fmt.Sprintf(`{"approved":{"at":"2026-01-01T00:00:00Z","hash":%q,"origin":{"type":%q,"location":%q,"spec":%q,"subpath":%q}}}`,
			h, o.typ, o.location, o.spec, o.subpath)
		os.WriteFile(filepath.Join(repo, ".review", name+".json"), []byte(rec), 0o644)
	}

	a, _ := newApp(t)
	res, err := a.MigrateSkm(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Migrated) != 3 {
		t.Fatalf("%+v", res)
	}
	lock, _ := store.LoadLock(a.Home)
	for _, name := range []string{"gamma", "delta"} {
		ls, ok := lock.Get(name)
		if !ok || ls.Source != store.SourceLocal || ls.Location != "" || ls.Subpath != "" || ls.UpstreamHash != "" {
			t.Fatalf("%s: local origin kept upstream fields: %+v", name, ls)
		}
	}
	if ls, _ := lock.Get("epsilon"); ls.Source != "github:o/e/epsilon" || ls.Location != "https://github.com/o/e" || ls.Subpath != "epsilon" {
		t.Fatalf("remote origin not migrated as remote: %+v", ls)
	}
	b, _ := os.ReadFile(a.Home.LockPath())
	for _, p := range []string{"mine/gamma", "/nonexistent/mine/delta"} {
		if strings.Contains(string(b), p) {
			t.Fatalf("migrated lock records the local path %q:\n%s", p, b)
		}
	}
}
