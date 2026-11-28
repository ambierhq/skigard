package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/ambierhq/skigard/internal/harness"
	"github.com/ambierhq/skigard/internal/skill"
	"github.com/ambierhq/skigard/internal/store"
	"github.com/ambierhq/skigard/internal/util"
)

// twoHarnesses registers two verified harnesses with their own skills dirs.
func twoHarnesses(t *testing.T, a *App, userHome string) (string, string) {
	t.Helper()
	d1, d2 := filepath.Join(userHome, ".one", "skills"), filepath.Join(userHome, ".two", "skills")
	if err := a.Home.Init(); err != nil {
		t.Fatal(err)
	}
	man, _ := store.LoadManifest(a.Home)
	man.Harness = []harness.Entry{
		{ID: "one", Name: "One", Global: d1, Project: ".one/skills", Verified: true, Dirs: []string{filepath.Dir(d1)}},
		{ID: "two", Name: "Two", Global: d2, Project: ".two/skills", Verified: true, Dirs: []string{filepath.Dir(d2)}},
	}
	if err := store.SaveManifest(a.Home, man); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(d1, 0o755)
	os.MkdirAll(d2, 0o755)
	return d1, d2
}

// approveReviewed adds name from a local dir with a manual review and approves it,
// so the lock carries a review record path.
func approveReviewed(t *testing.T, a *App, src, name string) {
	t.Helper()
	writeSkill(t, src, name, nil)
	addLocal(t, a, src, AddOpts{Skill: name})
	if _, err := a.RecordManual(name, "pass", "looked at it", "tester"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Approve(name, ApproveOpts{Confirm: yes}); err != nil {
		t.Fatal(err)
	}
}

func mustInstall(t *testing.T, a *App, o InstallOpts) {
	t.Helper()
	if _, _, err := a.Install(o); err != nil {
		t.Fatal(err)
	}
}

func mustRename(t *testing.T, a *App, from, to string) *RenameResult {
	t.Helper()
	res, err := a.Rename(from, to)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func mustVerify(t *testing.T, a *App) {
	t.Helper()
	ps, err := a.Verify()
	if err != nil || HasErrors(ps) {
		t.Fatalf("verify: %+v %v", ps, err)
	}
}

// snapshot records every path under roots: file bytes, link targets and modes, so a
// test can assert that a refused or rolled-back rename changed nothing.
func snapshot(t *testing.T, roots ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, root := range roots {
		err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if os.IsNotExist(err) && p == root {
				return filepath.SkipDir
			}
			if err != nil {
				return err
			}
			if d.Name() == ".lock" {
				return nil
			}
			fi, err := os.Lstat(p)
			if err != nil {
				return err
			}
			v := fi.Mode().String()
			switch {
			case fi.Mode()&os.ModeSymlink != 0:
				tgt, _ := os.Readlink(p)
				v += " -> " + tgt
			case fi.Mode().IsRegular():
				b, _ := os.ReadFile(p)
				v += " " + string(b)
			}
			out[p] = v
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func sameSnapshot(t *testing.T, before, after map[string]string) {
	t.Helper()
	if reflect.DeepEqual(before, after) {
		return
	}
	var diffs []string
	for p, v := range before {
		if after[p] != v {
			diffs = append(diffs, "changed or gone: "+p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			diffs = append(diffs, "new: "+p)
		}
	}
	sort.Strings(diffs)
	t.Fatalf("home changed:\n%s", strings.Join(diffs, "\n"))
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func installsOf(t *testing.T, a *App) []harness.Record {
	t.Helper()
	st, err := harness.LoadState(a.Home.InstallsPath())
	if err != nil {
		t.Fatal(err)
	}
	return st.Installs
}

func symlinkOnly(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("installs are copies on Windows")
	}
}

func TestRenameSymlinksInTwoHarnesses(t *testing.T) {
	symlinkOnly(t)
	a, userHome := newApp(t)
	d1, d2 := twoHarnesses(t, a, userHome)
	approveReviewed(t, a, t.TempDir(), "alpha")
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"one", "two"}})
	before := *lockEntry(t, a, "alpha")
	if before.Review == nil || before.Review.Record != "reviews/alpha/"+before.ContentHash[len("sha256:"):len("sha256:")+12]+".json" {
		t.Fatalf("fixture has no review record: %+v", before.Review)
	}
	oldRecord := before.Review.Record
	recBytes, _ := os.ReadFile(filepath.Join(a.Home.Root, oldRecord))

	res := mustRename(t, a, "alpha", "beta")
	if len(res.Installs) != 2 || !res.Installs[0].Moved || !res.Installs[1].Moved || len(res.Warnings) != 0 {
		t.Fatalf("%+v", res)
	}
	if res.SkillName != "alpha" {
		t.Fatalf("frontmatter note missing: %+v", res)
	}
	lock, _ := store.LoadLock(a.Home)
	if _, ok := lock.Get("alpha"); ok || len(lock.Skills) != 1 {
		t.Fatalf("old entry kept: %+v", lock.Skills)
	}
	after := *lockEntry(t, a, "beta")
	if after.Review.Record != "reviews/beta/"+strings.TrimPrefix(oldRecord, "reviews/alpha/") {
		t.Fatalf("record path: %s", after.Review.Record)
	}
	// Everything else, including the trust state, is byte-for-byte the same.
	want := before
	want.Name = "beta"
	rev := *before.Review
	rev.Record = after.Review.Record
	want.Review = &rev
	if !reflect.DeepEqual(want, after) {
		t.Fatalf("entry changed beyond the name:\nbefore %+v\nafter  %+v", want, after)
	}
	// The review bundle moved with its bytes unchanged (its "skill" field stays historical).
	if b, err := os.ReadFile(filepath.Join(a.Home.Root, after.Review.Record)); err != nil || string(b) != string(recBytes) {
		t.Fatalf("record: %v", err)
	}
	for _, p := range []string{a.Home.SkillDir("alpha"), filepath.Join(a.Home.ReviewsDir(), "alpha"), filepath.Join(d1, "alpha"), filepath.Join(d2, "alpha")} {
		if exists(p) {
			t.Errorf("%s still exists", p)
		}
	}
	assertReadOnly(t, a.Home.SkillDir("beta"))
	if m, _ := skill.Read(a.Home.SkillDir("beta")); m == nil || m.Name != "alpha" {
		t.Fatal("SKILL.md must not be rewritten")
	}
	for _, d := range []string{d1, d2} {
		if cur, err := os.Readlink(filepath.Join(d, "beta")); err != nil || cur != a.Home.SkillDir("beta") {
			t.Fatalf("link in %s: %q %v", d, cur, err)
		}
	}
	for _, r := range installsOf(t, a) {
		if r.Name != "beta" || filepath.Base(r.Path) != "beta" || r.Store != a.Home.SkillDir("beta") || r.Hash != before.ContentHash {
			t.Fatalf("record: %+v", r)
		}
	}
	mustVerify(t, a)
}

func TestRenameCopyAndProjectScope(t *testing.T) {
	a, userHome := newApp(t)
	d1, _ := twoHarnesses(t, a, userHome)
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	approveLocal(t, a, src, "alpha")
	proj := t.TempDir()
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"one"}, Copy: true})
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"two"}, Scope: "project", Project: proj})
	res := mustRename(t, a, "alpha", "beta")
	if len(res.Installs) != 2 || len(res.Warnings) != 0 {
		t.Fatalf("%+v", res)
	}
	for _, d := range []string{d1, filepath.Join(proj, ".two", "skills")} {
		fi, err := os.Lstat(filepath.Join(d, "beta"))
		if err != nil || !fi.IsDir() || exists(filepath.Join(d, "alpha")) {
			t.Fatalf("copy in %s not moved: %v", d, err)
		}
	}
	scopes := map[string]bool{}
	for _, r := range installsOf(t, a) {
		scopes[r.Scope] = true
		if r.Name != "beta" || r.Mode != harness.ModeCopy || r.Store != a.Home.SkillDir("beta") {
			t.Fatalf("%+v", r)
		}
	}
	if !scopes["user"] || !scopes["project"] {
		t.Fatalf("scopes %v", scopes)
	}
	mustVerify(t, a)

	// A project that no longer exists is a warning; its record follows the name.
	if err := os.RemoveAll(proj); err != nil {
		t.Fatal(err)
	}
	res = mustRename(t, a, "beta", "gamma")
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "is gone") {
		t.Fatalf("%+v", res)
	}
	for _, r := range installsOf(t, a) {
		if r.Name != "gamma" || filepath.Base(r.Path) != "gamma" {
			t.Fatalf("%+v", r)
		}
	}
	if !isDir(filepath.Join(d1, "gamma")) {
		t.Fatal("user copy not moved")
	}
}

func TestRenameModifiedCopyIsLeftAlone(t *testing.T) {
	a, userHome := newApp(t)
	d1, _ := twoHarnesses(t, a, userHome)
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	approveLocal(t, a, src, "alpha")
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"one"}, Copy: true})
	os.WriteFile(filepath.Join(d1, "alpha", "SKILL.md"), []byte("changed"), 0o644)
	res := mustRename(t, a, "alpha", "beta")
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "changed after install") || res.Installs[0].Moved {
		t.Fatalf("%+v", res)
	}
	if b, _ := os.ReadFile(filepath.Join(d1, "alpha", "SKILL.md")); string(b) != "changed" || exists(filepath.Join(d1, "beta")) {
		t.Fatal("modified copy was touched")
	}
}

func TestRenameInPluginAndMarketplace(t *testing.T) {
	a, warn := marketplaceApp(t)
	mustRename(t, a, "alpha", "beta")
	man, _ := store.LoadManifest(a.Home)
	if got := man.Plugins["dev"].Skills; !reflect.DeepEqual(got, []string{"beta"}) {
		t.Fatalf("plugin: %v", got)
	}
	skills := filepath.Join(a.Home.MarketplaceDir(), "plugins", "dev", "skills")
	if !isDir(filepath.Join(skills, "beta")) || exists(filepath.Join(skills, "alpha")) {
		t.Fatal("marketplace not rebuilt")
	}
	if warn.Len() != 0 {
		t.Fatalf("warnings: %s", warn)
	}
	mustBeInSync(t, a, "after rename")
}

func TestRenamePluginWithMarketplaceOff(t *testing.T) {
	a, _ := newApp(t)
	src := t.TempDir()
	writeSkill(t, src, "zeta", nil)
	writeSkill(t, src, "alpha", nil)
	approveLocal(t, a, src, "zeta")
	approveLocal(t, a, src, "alpha")
	if err := a.PluginCreate("dev", ""); err != nil {
		t.Fatal(err)
	}
	if err := a.PluginAdd("dev", []string{"alpha", "zeta"}); err != nil {
		t.Fatal(err)
	}
	res := mustRename(t, a, "alpha", "omega")
	man, _ := store.LoadManifest(a.Home)
	if got := man.Plugins["dev"].Skills; !reflect.DeepEqual(got, []string{"omega", "zeta"}) || !reflect.DeepEqual(res.Plugins, []string{"dev"}) {
		t.Fatalf("plugin: %v %v", got, res.Plugins)
	}
	if exists(a.Home.MarketplaceDir()) {
		t.Fatal("marketplace built while off")
	}
	mustVerify(t, a)
	// A hand-built marketplace is left alone and the rename says it is stale.
	if err := a.MarketplaceBuild(); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, a.Home.MarketplaceDir())
	res = mustRename(t, a, "omega", "alpha")
	sameSnapshot(t, before, snapshot(t, a.Home.MarketplaceDir()))
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "marketplace build") {
		t.Fatalf("%+v", res)
	}
}

func TestRenameForkAndLocalOriginalKeepTheirFields(t *testing.T) {
	a, _ := approvedStrict(t)
	mustEdit(t, a)
	editWorking(t, a, "mine\n")
	fork := *adoptAndApprove(t, a)
	if fork.UpstreamHash == "" || fork.Approval.Mode != store.ApprovalLocal {
		t.Fatalf("fixture is not a fork: %+v", fork)
	}
	mustRename(t, a, "alpha", "mine")
	got := *lockEntry(t, a, "mine")
	got.Name = "alpha"
	if !reflect.DeepEqual(fork, got) {
		t.Fatalf("fork changed:\n%+v\n%+v", fork, got)
	}
	mustVerify(t, a)

	a, _ = localOriginal(t)
	orig := *lockEntry(t, a, "alpha")
	mustRename(t, a, "alpha", "renamed")
	got = *lockEntry(t, a, "renamed")
	assertLocalEntry(t, &got)
	got.Name = "alpha"
	if !reflect.DeepEqual(orig, got) {
		t.Fatalf("local original changed:\n%+v\n%+v", orig, got)
	}
	mustVerify(t, a)
}

func TestRenameRefusals(t *testing.T) {
	a, userHome := newApp(t)
	d1, _ := twoHarnesses(t, a, userHome)
	src := t.TempDir()
	for _, n := range []string{"alpha", "beta"} {
		writeSkill(t, src, n, nil)
		approveLocal(t, a, src, n)
	}
	writeSkill(t, src, "queued", nil)
	addLocal(t, a, src, AddOpts{Skill: "queued"})
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"one"}, Copy: true})
	cases := []struct {
		name, from, to, want string
		setup, undo          func()
	}{
		{name: "unknown old", from: "nope", to: "gamma", want: "not approved"},
		{name: "same name", from: "alpha", to: "alpha", want: "already called"},
		{name: "new approved", from: "alpha", to: "beta", want: "already an approved skill"},
		{name: "new in quarantine", from: "alpha", to: "queued", want: "already in quarantine"},
		{name: "bad old", from: "../alpha", to: "gamma", want: "invalid name"},
		{name: "unmanaged at new", from: "alpha", to: "gamma", want: "not managed by skigard",
			setup: func() { os.MkdirAll(filepath.Join(d1, "gamma"), 0o755) }, undo: func() { os.RemoveAll(filepath.Join(d1, "gamma")) }},
		{name: "skills/new exists", from: "alpha", to: "gamma", want: "already exists",
			setup: func() { os.MkdirAll(a.Home.SkillDir("gamma"), 0o755) }, undo: func() { os.RemoveAll(a.Home.SkillDir("gamma")) }},
		{name: "reviews/new exists", from: "alpha", to: "gamma", want: "already exists",
			setup: func() { os.MkdirAll(filepath.Join(a.Home.ReviewsDir(), "gamma"), 0o755) },
			undo:  func() { os.RemoveAll(filepath.Join(a.Home.ReviewsDir(), "gamma")) }},
		{name: "old has a baseline", from: "alpha", to: "gamma", want: "staged in quarantine",
			setup: func() { os.MkdirAll(a.Home.BasePath("alpha"), 0o700) }, undo: func() { os.RemoveAll(a.Home.BasePath("alpha")) }},
		{name: "old editing", from: "beta", to: "gamma", want: "editable working copy",
			setup: func() {
				if _, err := a.Edit("beta"); err != nil {
					t.Fatal(err)
				}
			}, undo: func() { _ = a.Reject("beta") }},
		{name: "old staged update", from: "alpha", to: "gamma", want: "staged in quarantine",
			setup: func() { addLocal(t, a, src, AddOpts{Skill: "alpha", Force: true}) }, undo: func() { _ = a.Reject("alpha") }},
		{name: "hash mismatch", from: "alpha", to: "gamma", want: "skigard verify",
			setup: func() {
				util.MakeWritable(a.Home.SkillDir("alpha"))
				os.WriteFile(filepath.Join(a.Home.SkillDir("alpha"), "extra.md"), []byte("x"), 0o644)
			}, undo: func() {
				os.Remove(filepath.Join(a.Home.SkillDir("alpha"), "extra.md"))
				_ = util.MakeReadOnly(a.Home.SkillDir("alpha"))
			}},
	}
	roots := []string{a.Home.Root, userHome}
	for _, c := range cases {
		if c.setup != nil {
			c.setup()
		}
		before := snapshot(t, roots...)
		_, err := a.Rename(c.from, c.to)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s: want %q, got %v", c.name, c.want, err)
		}
		sameSnapshot(t, before, snapshot(t, roots...))
		if c.undo != nil {
			c.undo()
		}
	}
	mustVerify(t, a)
}

func TestRenameValidatesNewName(t *testing.T) {
	a, _ := newApp(t)
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	approveLocal(t, a, src, "alpha")
	before := snapshot(t, a.Home.Root)
	bad := []string{"", ".", "..", "../x", "a/b", `a\b`, "/abs", "Beta", "has space", "-lead", "trail-", "dou--ble", "under_score",
		"con", "nul", "x\x00", "é", strings.Repeat("a", 65), "a.b"}
	for _, n := range bad {
		if err := CheckNewSkillName(n); err == nil {
			t.Errorf("%q accepted", n)
		}
		if _, err := a.Rename("alpha", n); err == nil {
			t.Errorf("rename to %q accepted", n)
		}
	}
	sameSnapshot(t, before, snapshot(t, a.Home.Root))
	for _, n := range []string{"b", "beta", "beta-2", "a1", strings.Repeat("a", 64)} {
		if err := CheckNewSkillName(n); err != nil {
			t.Errorf("%q refused: %v", n, err)
		}
	}
}

// FuzzCheckNewSkillName: whatever it accepts is one lowercase path component that both
// name checks agree on, so a rename can never escape skills/, reviews/ or a harness dir.
func FuzzCheckNewSkillName(f *testing.F) {
	for _, s := range []string{"alpha", "a-b", "..", "a/b", "A", "con", "", "x\\y", "a--b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, n string) {
		if CheckNewSkillName(n) != nil {
			return
		}
		if util.CheckName(n) != nil || !skill.ValidName(n) || filepath.Base(n) != n || n == "." || n == ".." ||
			strings.ContainsAny(n, `/\:`) || strings.ToLower(n) != n || filepath.Join("x", n) != "x"+string(filepath.Separator)+n {
			t.Fatalf("accepted unsafe name %q", n)
		}
	})
}

func TestRenameRefusedInAgent(t *testing.T) {
	a, _ := newApp(t)
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	approveLocal(t, a, src, "alpha")
	before := snapshot(t, a.Home.Root)
	inAgent(a)
	if _, err := a.Rename("alpha", "beta"); util.CodeOf(err) != util.ExitPolicy || !strings.Contains(err.Error(), "agent") {
		t.Fatalf("env marker: %v", err)
	}
	a.Env.Getenv = func(string) string { return "" }
	a.AgentAncestor = func() (string, bool) { return "Claude Code", true }
	if _, err := a.Rename("alpha", "beta"); util.CodeOf(err) != util.ExitPolicy || !strings.Contains(err.Error(), "Claude Code") {
		t.Fatalf("ancestor: %v", err)
	}
	sameSnapshot(t, before, snapshot(t, a.Home.Root))
}

func TestRenameLeavesForeignLinkAlone(t *testing.T) {
	symlinkOnly(t)
	a, userHome := newApp(t)
	d1, d2 := twoHarnesses(t, a, userHome)
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	approveLocal(t, a, src, "alpha")
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"one", "two"}})
	elsewhere := t.TempDir()
	old := filepath.Join(d2, "alpha")
	os.Remove(old)
	if err := os.Symlink(elsewhere, old); err != nil {
		t.Fatal(err)
	}
	res := mustRename(t, a, "alpha", "beta")
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "left it alone") {
		t.Fatalf("%+v", res)
	}
	if cur, _ := os.Readlink(old); cur != elsewhere {
		t.Fatalf("foreign link changed: %s", cur)
	}
	for _, d := range []string{d1, d2} {
		if cur, _ := os.Readlink(filepath.Join(d, "beta")); cur != a.Home.SkillDir("beta") {
			t.Fatalf("%s: %s", d, cur)
		}
	}
	if exists(filepath.Join(d1, "alpha")) {
		t.Fatal("managed link not removed")
	}
	mustVerify(t, a)
}

// noWriteAsRoot skips tests that rely on permission bits, which root ignores.
func noWriteAsRoot(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs Unix permission bits enforced")
	}
}

func TestRenameRollsBackWhenAHarnessDirIsUnwritable(t *testing.T) {
	noWriteAsRoot(t)
	a, userHome := newApp(t)
	_, d2 := twoHarnesses(t, a, userHome)
	approveReviewed(t, a, t.TempDir(), "alpha")
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"one", "two"}})
	if err := a.PluginCreate("dev", ""); err != nil {
		t.Fatal(err)
	}
	if err := a.PluginAdd("dev", []string{"alpha"}); err != nil {
		t.Fatal(err)
	}
	roots := []string{a.Home.Root, userHome}
	before := snapshot(t, roots...)
	os.Chmod(d2, 0o555) // the second harness: the first one is already relinked when this fails
	defer os.Chmod(d2, 0o755)
	_, err := a.Rename("alpha", "beta")
	if err == nil || util.CodeOf(err) != util.ExitUsage || !strings.Contains(err.Error(), "rolled back") || !strings.Contains(err.Error(), "unchanged") {
		t.Fatalf("%v", err)
	}
	os.Chmod(d2, 0o755)
	sameSnapshot(t, before, snapshot(t, roots...))
	mustVerify(t, a)
}

func TestRenameRollsBackWhenTheLockCannotBeWritten(t *testing.T) {
	noWriteAsRoot(t)
	a, userHome := newApp(t)
	twoHarnesses(t, a, userHome)
	approveReviewed(t, a, t.TempDir(), "alpha")
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"one", "two"}, Copy: true})
	roots := []string{a.Home.Root, userHome}
	before := snapshot(t, roots...)
	// skills/, reviews/, state/ and the harness dirs stay writable, so every move and
	// installs.json succeed; only the lock (written in the home root) fails, last.
	os.Chmod(a.Home.Root, 0o555)
	defer os.Chmod(a.Home.Root, 0o755)
	_, err := a.Rename("alpha", "beta")
	if err == nil || !strings.Contains(err.Error(), "skigard.lock") || !strings.Contains(err.Error(), "rolled back") {
		t.Fatalf("%v", err)
	}
	os.Chmod(a.Home.Root, 0o755)
	sameSnapshot(t, before, snapshot(t, roots...))
	mustVerify(t, a)
}

func TestRenameRoundTrip(t *testing.T) {
	a, userHome := newApp(t)
	twoHarnesses(t, a, userHome)
	approveReviewed(t, a, t.TempDir(), "alpha")
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"one"}})
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"two"}, Copy: true})
	if err := a.PluginCreate("dev", ""); err != nil {
		t.Fatal(err)
	}
	if err := a.PluginAdd("dev", []string{"alpha"}); err != nil {
		t.Fatal(err)
	}
	roots := []string{a.Home.Root, userHome}
	before := snapshot(t, roots...)
	mustRename(t, a, "alpha", "beta")
	mustVerify(t, a)
	mustRename(t, a, "beta", "alpha")
	sameSnapshot(t, before, snapshot(t, roots...))
	mustVerify(t, a)
}

func TestRenameDoesNotTouchAPrefixName(t *testing.T) {
	a, userHome := newApp(t)
	d1, _ := twoHarnesses(t, a, userHome)
	src := t.TempDir()
	approveReviewed(t, a, src, "foo")
	approveReviewed(t, a, src, "foobar")
	mustInstall(t, a, InstallOpts{Names: []string{"foo", "foobar"}, To: []string{"one", "two"}})
	if err := a.PluginCreate("dev", ""); err != nil {
		t.Fatal(err)
	}
	if err := a.PluginAdd("dev", []string{"foo", "foobar"}); err != nil {
		t.Fatal(err)
	}
	keep := func() map[string]string {
		s := snapshot(t, a.Home.SkillDir("foobar"), filepath.Join(a.Home.ReviewsDir(), "foobar"), filepath.Join(d1, "foobar"))
		ls := *lockEntry(t, a, "foobar")
		rev := *ls.Review
		ls.Review = nil
		s["lock"] = fmt.Sprintf("%+v %+v", ls, rev)
		for _, r := range installsOf(t, a) {
			if r.Name == "foobar" {
				s["install "+r.Path] = fmt.Sprintf("%+v", r)
			}
		}
		return s
	}
	before := keep()
	mustRename(t, a, "foo", "baz")
	sameSnapshot(t, before, keep())
	man, _ := store.LoadManifest(a.Home)
	if got := man.Plugins["dev"].Skills; !reflect.DeepEqual(got, []string{"baz", "foobar"}) {
		t.Fatalf("plugin %v", got)
	}
	mustVerify(t, a)
}

func TestRenameTakesTheHomeLock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the Windows lock waits before failing")
	}
	a, _ := newApp(t)
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	approveLocal(t, a, src, "alpha")
	unlock, err := a.Home.Lock()
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if _, err := a.Rename("alpha", "beta"); err == nil || !strings.Contains(err.Error(), "another skigard process") {
		t.Fatalf("%v", err)
	}
	if !isDir(a.Home.SkillDir("alpha")) {
		t.Fatal("renamed while locked")
	}
}

// After a rename, the edit + adopt path the note points at works under the new name.
func TestRenameThenEditAndAdoptFixesTheFrontmatter(t *testing.T) {
	a, _ := localOriginal(t)
	mustRename(t, a, "alpha", "beta")
	if _, err := a.Edit("beta"); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(a.Home.QuarantineSkill("beta"), "SKILL.md")
	os.WriteFile(p, []byte(fmt.Sprintf(goodSkill, "beta", "beta", "beta")), 0o644)
	if _, err := a.Adopt(context.Background(), "beta"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Approve("beta", ApproveOpts{Confirm: yes}); err != nil {
		t.Fatal(err)
	}
	if m, _ := skill.Read(a.Home.SkillDir("beta")); m == nil || m.Name != "beta" {
		t.Fatalf("%+v", m)
	}
	mustVerify(t, a)
}

// The install record's Store field is not trusted: a tampered Store that points at a foreign
// directory must not authorise removing a link that really points elsewhere.
func TestRenameIgnoresTamperedStore(t *testing.T) {
	symlinkOnly(t)
	a, userHome := newApp(t)
	_, d2 := twoHarnesses(t, a, userHome)
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	approveLocal(t, a, src, "alpha")
	mustInstall(t, a, InstallOpts{Names: []string{"alpha"}, To: []string{"one", "two"}})
	foreign := t.TempDir()
	old := filepath.Join(d2, "alpha")
	os.Remove(old)
	if err := os.Symlink(foreign, old); err != nil {
		t.Fatal(err)
	}
	st, err := harness.LoadState(a.Home.InstallsPath())
	if err != nil {
		t.Fatal(err)
	}
	for i := range st.Installs {
		if st.Installs[i].Path == old {
			st.Installs[i].Store = foreign
		}
	}
	if err := st.Save(a.Home.InstallsPath()); err != nil {
		t.Fatal(err)
	}
	res := mustRename(t, a, "alpha", "beta")
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "left it alone") {
		t.Fatalf("%+v", res)
	}
	if cur, _ := os.Readlink(old); cur != foreign {
		t.Fatalf("foreign link changed: %s", cur)
	}
}

// A marketplace rebuild that fails after the lock is committed leaves the rename in place and
// warns; `skigard marketplace build` is the fix, not a rollback.
func TestRenameMarketplaceFailureKeepsTheRename(t *testing.T) {
	a, warn := marketplaceApp(t)
	src := t.TempDir()
	writeSkill(t, src, "zeta", nil)
	approveLocal(t, a, src, "zeta")
	if err := a.PluginAdd("dev", []string{"zeta"}); err != nil {
		t.Fatal(err)
	}
	// zeta no longer matches its approved hash, so the marketplace render refuses it.
	zeta := a.Home.SkillDir("zeta")
	util.MakeWritable(zeta)
	if err := os.WriteFile(filepath.Join(zeta, "SKILL.md"), []byte("tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	warn.Reset()
	mustRename(t, a, "alpha", "beta")
	lock, _ := store.LoadLock(a.Home)
	if _, ok := lock.Get("alpha"); ok {
		t.Fatal("rename rolled back")
	}
	if _, ok := lock.Get("beta"); !ok {
		t.Fatal("beta not in the lock")
	}
	if !isDir(a.Home.SkillDir("beta")) {
		t.Fatal("skills/beta missing")
	}
	if !strings.Contains(warn.String(), "could not rebuild marketplace") || !strings.Contains(warn.String(), "marketplace build") {
		t.Fatalf("no warning: %q", warn.String())
	}
}
