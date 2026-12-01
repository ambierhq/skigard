package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ambierhq/skigard/internal/review"
	"github.com/ambierhq/skigard/internal/store"
)

func quarantinedRemote(t *testing.T, mode string) *App {
	t.Helper()
	a, _ := newApp(t)
	setSettings(t, a, store.Settings{Mode: mode})
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	addLocal(t, a, remoteSource(t, a, src), AddOpts{Skill: "alpha"})
	return a
}

func TestAdoptEditedUnapproved(t *testing.T) {
	for _, mode := range []string{"auto", "strict"} {
		t.Run(mode, func(t *testing.T) {
			a := quarantinedRemote(t, mode)
			before, err := store.LoadMeta(a.Home, "alpha")
			if err != nil {
				t.Fatal(err)
			}
			before.Review = &review.Record{Verdict: "pass"}
			if err := before.Save(a.Home); err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(a.Home.QuarantineSkill("alpha"), "SKILL.md")
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, append(b, []byte("\nMy local edit.\n")...), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := a.AdoptAndApprove(context.Background(), "alpha", AdoptOpts{})
			if err != nil {
				t.Fatal(err)
			}
			if out.Hash == before.ContentHash || out.Score != 10 {
				t.Fatalf("%+v", out)
			}
			if mode == "auto" {
				if out.Decision != DecisionAdopted {
					t.Fatalf("%+v", out)
				}
				ls := lockEntry(t, a, "alpha")
				if ls.Review != nil {
					t.Fatal("old review was reused")
				}
				if ls.UpstreamHash != before.ContentHash || ls.Source != before.Source {
					t.Fatalf("lost provenance: %+v", ls)
				}
				b, err = os.ReadFile(filepath.Join(a.Home.SkillDir("alpha"), "SKILL.md"))
			} else {
				if out.Decision != DecisionNeedsApproval {
					t.Fatalf("%+v", out)
				}
				meta, e := store.LoadMeta(a.Home, "alpha")
				if e != nil {
					t.Fatal(e)
				}
				if meta.UpstreamHash != before.ContentHash || meta.Review != nil {
					t.Fatalf("%+v", meta)
				}
				b, err = os.ReadFile(p)
			}
			if err != nil || !strings.Contains(string(b), "My local edit") {
				t.Fatalf("edit lost: %v", err)
			}
		})
	}
}

func TestAdoptUnapprovedReviewFailureStopsApproval(t *testing.T) {
	a := quarantinedRemote(t, "auto")
	fakeReviewer(t, a, "fail")
	out, err := a.AdoptAndApprove(context.Background(), "alpha", AdoptOpts{Review: true, ReviewOpts: ReviewOpts{Harness: "pi"}})
	if err != nil {
		t.Fatal(err)
	}
	if out.Decision != DecisionWarned || !out.Safety.HardStop || !inQuarantine(a, "alpha") {
		t.Fatalf("%+v", out)
	}
}

func TestAdoptInvalidQuarantinePreservesEdits(t *testing.T) {
	a := quarantinedRemote(t, "auto")
	before, err := store.LoadMeta(a.Home, "alpha")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(a.Home.QuarantineSkill("alpha"), "SKILL.md")
	if err := os.WriteFile(p, []byte("invalid edited content"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := a.AdoptAndApprove(context.Background(), "alpha", AdoptOpts{}); err == nil {
		t.Fatal("expected invalid skill to fail")
	}
	b, err := os.ReadFile(p)
	if err != nil || string(b) != "invalid edited content" {
		t.Fatalf("edit lost: %q %v", b, err)
	}
	after, err := store.LoadMeta(a.Home, "alpha")
	if err != nil || after.ContentHash != before.ContentHash {
		t.Fatalf("metadata changed: %+v %v", after, err)
	}
}
