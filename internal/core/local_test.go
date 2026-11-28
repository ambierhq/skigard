package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ambierhq/skigard/internal/store"
)

// localOriginal approves "alpha" from a local directory in strict mode.
func localOriginal(t *testing.T) (*App, string) {
	t.Helper()
	a, _ := newApp(t)
	setSettings(t, a, store.Settings{Mode: "strict"})
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	addLocal(t, a, src, AddOpts{Skill: "alpha"})
	if _, err := a.Approve("alpha", ApproveOpts{Confirm: yes}); err != nil {
		t.Fatal(err)
	}
	return a, src
}

// assertNoPath fails if path appears in the lock or any review record.
func assertNoPath(t *testing.T, a *App, path string) {
	t.Helper()
	b, err := os.ReadFile(a.Home.LockPath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), path) {
		t.Errorf("lock records the machine path %s:\n%s", path, b)
	}
	n := 0
	filepath.WalkDir(filepath.Join(a.Home.Root, "reviews"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		n++
		if b, _ := os.ReadFile(p); strings.Contains(string(b), path) {
			t.Errorf("review record %s records the machine path %s", p, path)
		}
		return nil
	})
	if n == 0 {
		t.Error("no review record written")
	}
}

func assertLocalEntry(t *testing.T, ls *store.LockSkill) {
	t.Helper()
	if ls == nil || ls.Source != store.SourceLocal || ls.Location != "" || ls.Subpath != "" || ls.UpstreamHash != "" {
		t.Fatalf("not a local original: %+v", ls)
	}
}

func TestLocalAddRecordsNoPath(t *testing.T) {
	a, src := localOriginal(t)
	assertLocalEntry(t, lockEntry(t, a, "alpha"))
	assertNoPath(t, a, src)
	b, _ := os.ReadFile(a.Home.LockPath())
	if strings.Contains(string(b), "location") || strings.Contains(string(b), "subpath") {
		t.Errorf("empty location/subpath written:\n%s", b)
	}
	es, err := a.List()
	if err != nil || len(es) != 1 || es[0].Source != store.SourceLocal {
		t.Fatalf("%+v %v", es, err)
	}
	if ps, _ := a.Verify(); HasErrors(ps) {
		t.Fatalf("verify: %+v", ps)
	}

	// The auto path writes the same entry.
	b2, userHome := newApp(t)
	customHarness(t, b2, userHome)
	src2 := t.TempDir()
	writeSkill(t, src2, "alpha", nil)
	if oc := addInstall(t, b2, src2, AddInstallOpts{Add: AddOpts{Skill: "alpha"}}); oc.Decision != DecisionInstalled {
		t.Fatalf("%+v", oc)
	}
	ls := lockEntry(t, b2, "alpha")
	assertLocalEntry(t, ls)
	if ls.Approval.Mode != store.ApprovalAuto {
		t.Fatalf("%+v", ls.Approval)
	}
	assertNoPath(t, b2, src2)
}

func TestUpdateLocalOriginalIsANote(t *testing.T) {
	a, src := localOriginal(t)
	rewriteSkill(src, "alpha", "changed on disk\n") // never read again
	before := lockEntry(t, a, "alpha")
	rs, err := a.Update(context.Background(), nil)
	if err != nil || len(rs) != 1 {
		t.Fatalf("%+v %v", rs, err)
	}
	r := rs[0]
	want := "local skill, no upstream; change it with `skigard edit alpha` + `skigard adopt alpha`, or `skigard add PATH --force`"
	if r.Changed || r.Applied || r.Note != want || inQuarantine(a, "alpha") {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Stat(a.Home.MetaPath("alpha")); err == nil {
		t.Error("update left quarantine metadata")
	}
	if after := lockEntry(t, a, "alpha"); after.ContentHash != before.ContentHash {
		t.Error("lock changed")
	}
}

func TestEditAndAdoptLocalOriginalIsNotAFork(t *testing.T) {
	a, src := localOriginal(t)
	before := lockEntry(t, a, "alpha")
	q := mustEdit(t, a)
	if q.Meta.Source != store.SourceLocal || q.Meta.Location != "" || q.Meta.UpstreamHash != "" {
		t.Fatalf("%+v", q.Meta)
	}
	editWorking(t, a, "mine\n")
	q, err := a.Adopt(context.Background(), "alpha")
	if err != nil || q.NoChanges || q.Meta.UpstreamHash != "" {
		t.Fatalf("%+v %v", q, err)
	}
	d, err := a.DiffAgainst("alpha")
	if err != nil || d.Phrase != "comparing the approved version in skills/ with your edit in quarantine" || !strings.Contains(d.Text, "+ mine") {
		t.Fatalf("%+v %v", d, err)
	}
	summary := approveSummary(t, a, "alpha", ApproveOpts{})
	if !strings.Contains(summary, "LOCAL EDIT") || strings.Contains(summary, "LOCAL FORK") || strings.Contains(summary, "mode local") || strings.Contains(summary, "replaces your local edits") {
		t.Errorf("summary:\n%s", summary)
	}
	ls := lockEntry(t, a, "alpha")
	assertLocalEntry(t, ls)
	if ls.ContentHash == before.ContentHash || ls.Approval.Mode != store.ApprovalHuman {
		t.Fatalf("%+v", ls)
	}
	assertNoPath(t, a, src)
	// Still a local original afterwards: update is a note.
	if rs, _ := a.Update(context.Background(), nil); rs[0].Changed || !strings.HasPrefix(rs[0].Note, "local skill, no upstream") {
		t.Fatalf("%+v", rs)
	}
}

func TestInPlaceAdoptLocalOriginalHasNoBaseline(t *testing.T) {
	a, _ := localOriginal(t)
	editLocal(t, a, "mine\n")
	q, err := a.Adopt(context.Background(), "alpha")
	if err != nil || q.Meta.UpstreamHash != "" || !strings.Contains(q.BaselineWarning, "no upstream") || isDir(a.Home.BasePath("alpha")) {
		t.Fatalf("%+v %v", q, err)
	}
	ls := adoptAndApprove2(t, a)
	assertLocalEntry(t, ls)
	if ls.Approval.Mode != store.ApprovalHuman {
		t.Fatalf("%+v", ls)
	}
}

func TestAdoptAutoLocalOriginalIsNotAFork(t *testing.T) {
	a, userHome := newApp(t)
	customHarness(t, a, userHome)
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	addInstall(t, a, src, AddInstallOpts{Add: AddOpts{Skill: "alpha"}})
	before := lockEntry(t, a, "alpha")
	mustEdit(t, a)
	editWorking(t, a, "mine\n")
	out, err := a.AdoptAndApprove(context.Background(), "alpha", AdoptOpts{})
	if err != nil || out.Decision != DecisionAdopted {
		t.Fatalf("%+v %v", out, err)
	}
	ls := lockEntry(t, a, "alpha")
	assertLocalEntry(t, ls)
	if ls.ContentHash == before.ContentHash || ls.Approval.Mode != store.ApprovalAuto {
		t.Fatalf("%+v", ls)
	}
}

// Regression: an edit of a GitHub skill is still a fork, recorded as mode local.
func TestAdoptRemoteForkStillRecordsUpstream(t *testing.T) {
	a, _ := approvedStrict(t)
	before := lockEntry(t, a, "alpha")
	if before.Source != "github:o/up/alpha" || before.Location != "https://github.com/o/up" || before.Subpath != "alpha" {
		t.Fatalf("%+v", before)
	}
	mustEdit(t, a)
	editWorking(t, a, "mine\n")
	ls := adoptAndApprove(t, a)
	if ls.UpstreamHash != before.ContentHash || ls.Approval.Mode != store.ApprovalLocal || ls.Location != before.Location || ls.Source != before.Source {
		t.Fatalf("%+v", ls)
	}
}

// An entry written before local originals recorded the absolute path as source and
// location. It keeps loading and updating from that path; it is not migrated.
func TestOldAbsolutePathEntryStillWorks(t *testing.T) {
	a, src := localOriginal(t)
	lock, err := store.LoadLock(a.Home)
	if err != nil {
		t.Fatal(err)
	}
	ls, _ := lock.Get("alpha")
	ls.Source, ls.Location, ls.Subpath = filepath.Join(src, "alpha"), src, "alpha"
	lock.Put(*ls)
	if err := lock.Save(a.Home); err != nil {
		t.Fatal(err)
	}
	if !lockEntry(t, a, "alpha").LocalOrigin() {
		t.Fatal("an absolute-path entry is a local origin")
	}
	rs, err := a.Update(context.Background(), nil)
	if err != nil || rs[0].Changed || rs[0].Note != "up to date" {
		t.Fatalf("%+v %v", rs, err)
	}
	if lockEntry(t, a, "alpha").Location != src {
		t.Fatal("update migrated the entry")
	}
	rewriteSkill(src, "alpha", "v2\n")
	if rs, err = a.Update(context.Background(), nil); err != nil || !rs[0].Changed || !inQuarantine(a, "alpha") {
		t.Fatalf("%+v %v", rs, err)
	}
	a.Reject("alpha")
	// An in-place edit still rebuilds its baseline from the path, but is not a fork.
	rewriteSkill(src, "alpha", "")
	editLocal(t, a, "mine\n")
	q, err := a.Adopt(context.Background(), "alpha")
	if err != nil || q.BaselineWarning != "" || !isDir(a.Home.BasePath("alpha")) || q.Meta.UpstreamHash != "" {
		t.Fatalf("%+v %v", q, err)
	}
	a.Reject("alpha")
	// A missing directory is a note, not a panic.
	os.RemoveAll(src)
	if rs, err = a.Update(context.Background(), nil); err != nil || rs[0].Changed || !strings.Contains(rs[0].Note, "fetch failed") {
		t.Fatalf("%+v %v", rs, err)
	}
}

func TestAddForceOverLocalOriginal(t *testing.T) {
	a, src := localOriginal(t)
	before := lockEntry(t, a, "alpha")
	if _, err := a.Add(context.Background(), src, AddOpts{Skill: "alpha"}); err == nil || !strings.Contains(err.Error(), "already approved") {
		t.Fatalf("%v", err)
	}
	other := t.TempDir()
	writeSkill(t, other, "alpha", map[string]string{"notes.md": "new\n"})
	qs := addLocal(t, a, other, AddOpts{Skill: "alpha", Force: true})
	if qs[0].Meta.Source != filepath.Join(other, "alpha") {
		t.Fatalf("quarantine meta keeps the real path while it is fetched: %+v", qs[0].Meta)
	}
	ls := adoptAndApprove2(t, a)
	assertLocalEntry(t, ls)
	if ls.ContentHash == before.ContentHash || ls.Approval.Mode != store.ApprovalHuman {
		t.Fatalf("%+v", ls)
	}
	assertNoPath(t, a, other)
	assertNoPath(t, a, src)
}

func TestAllowRefusesLocalSource(t *testing.T) {
	a, _ := localOriginal(t)
	if _, err := a.ResolveAllowSource("alpha"); err == nil || !strings.Contains(err.Error(), "local skill") {
		t.Fatalf("%v", err)
	}
	if err := (store.AllowRule{Source: store.SourceLocal, Rules: []string{"SKG-NET-001"}, Reason: "r"}).Validate(); err == nil {
		t.Fatal("an allowance for every local skill accepted")
	}
}
