package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/ambierhq/skigard/internal/store"
	"github.com/ambierhq/skigard/skills"
)

func bundledFS() fstest.MapFS {
	return fstest.MapFS{
		"howto/SKILL.md":            {Data: []byte("---\nname: howto\ndescription: demo skill\n---\nBe brief.\n")},
		"howto/references/other.md": {Data: []byte("More.\n")},
	}
}

func TestInstallBundledNoHarness(t *testing.T) {
	a, _ := newApp(t)
	oc, note, err := a.InstallBundled(context.Background(), bundledFS(), "howto")
	if err != nil || oc != nil || note == "" {
		t.Fatalf("want a skip note, got oc=%v note=%q err=%v", oc, note, err)
	}
	if a.HasSkill("howto") {
		t.Fatal("skill was approved without a harness")
	}
}

func TestInstallBundledAuto(t *testing.T) {
	a, user := newApp(t)
	os.MkdirAll(filepath.Join(user, ".claude"), 0o755)
	oc, _, err := a.InstallBundled(context.Background(), bundledFS(), "howto")
	if err != nil || oc == nil || oc.Decision != DecisionInstalled {
		t.Fatalf("got %+v err=%v", oc, err)
	}
	if _, err := os.Stat(filepath.Join(user, ".claude", "skills", "howto", "references", "other.md")); err != nil {
		t.Fatal(err)
	}
	lock, _ := store.LoadLock(a.Home)
	if ls, _ := lock.Get("howto"); ls.Approval.Mode != store.ApprovalAuto {
		t.Fatalf("approval %+v", ls.Approval)
	}
}

func TestInstallBundledStrictWaitsForHuman(t *testing.T) {
	a, user := newApp(t)
	os.MkdirAll(filepath.Join(user, ".claude"), 0o755)
	setSettings(t, a, store.Settings{Mode: "strict"})
	oc, _, err := a.InstallBundled(context.Background(), bundledFS(), "howto")
	if err != nil || oc == nil || oc.Decision != DecisionNeedsApproval {
		t.Fatalf("got %+v err=%v", oc, err)
	}
	if a.HasSkill("howto") {
		t.Fatal("strict mode approved without a human")
	}
}

// The skill we ship must clear the default threshold, or `init` would leave it in quarantine.
func TestShippedSkillClearsDefaultThreshold(t *testing.T) {
	a, user := newApp(t)
	os.MkdirAll(filepath.Join(user, ".claude"), 0o755)
	oc, _, err := a.InstallBundled(context.Background(), skills.Bundled, skills.BundledName)
	if err != nil || oc == nil || oc.Decision != DecisionInstalled {
		t.Fatalf("bundled skill: %+v err=%v", oc, err)
	}
	if oc.Score < 10 {
		t.Fatalf("score %d: %v", oc.Score, oc.Reasons)
	}
}
