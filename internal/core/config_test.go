package core

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/ambierhq/skigard/internal/util"
)

func TestConfigSet(t *testing.T) {
	a, _ := newApp(t)
	asked := 0
	yes := func(summary, want string) error { asked++; return nil }
	no := func(summary, want string) error { return util.Cancelled("no") }

	if v, err := a.ConfigGet("mode"); err != nil || v != "auto" {
		t.Fatalf("default mode: %q %v", v, err)
	}
	if _, err := a.ConfigSet("mode", "strict", nil); err == nil {
		t.Fatal("mode changed without a confirmer")
	}
	if _, err := a.ConfigSet("mode", "strict", no); err == nil {
		t.Fatal("mode changed after a declined prompt")
	}
	if v, _ := a.ConfigGet("mode"); v != "auto" {
		t.Fatalf("mode changed anyway: %s", v)
	}
	if old, err := a.ConfigSet("mode", "strict", yes); err != nil || old != "auto" || asked != 1 {
		t.Fatalf("set mode: %q %v %d", old, err, asked)
	}
	if _, err := a.ConfigSet("threshold", "0", yes); err == nil {
		t.Fatal("threshold 0 accepted")
	}
	if _, err := a.ConfigSet("threshold", "8", yes); err != nil {
		t.Fatal(err)
	}
	if v, _ := a.ConfigGet("threshold"); v != "8" {
		t.Fatalf("threshold %s", v)
	}
	// auto_review needs no human
	if _, err := a.ConfigSet("auto_review", "true", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ConfigSet("bogus", "1", yes); err == nil {
		t.Fatal("unknown key accepted")
	}
}

func TestConfigSetRefusedInAgent(t *testing.T) {
	a, _ := newApp(t)
	inAgent(a)
	called := false
	confirm := func(string, string) error { called = true; return nil }
	for _, kv := range [][2]string{{"mode", "strict"}, {"threshold", "1"}} {
		_, err := a.ConfigSet(kv[0], kv[1], confirm)
		var ue *util.Error
		if !errors.As(err, &ue) || ue.Code != util.ExitPolicy || !strings.Contains(err.Error(), "inside an agent") {
			t.Fatalf("%s: %v", kv[0], err)
		}
	}
	if called {
		t.Fatal("the prompt ran inside an agent")
	}
}

func TestConfigMarketplace(t *testing.T) {
	a, _ := newApp(t)
	src := t.TempDir()
	writeSkill(t, src, "alpha", nil)
	approveLocal(t, a, src, "alpha")
	if v, _ := a.ConfigGet("marketplace"); v != "false" {
		t.Fatalf("default %q", v)
	}
	if _, err := a.ConfigSet("marketplace", "maybe", nil); err == nil {
		t.Fatal("bad value accepted")
	}
	// Needs no human, and works inside an agent like auto_review.
	inAgent(a)
	old, err := a.ConfigSet("marketplace", "true", nil)
	if err != nil || old != "false" {
		t.Fatalf("%q %v", old, err)
	}
	if v, _ := a.ConfigGet("marketplace"); v != "true" {
		t.Fatalf("got %q", v)
	}
	if _, err := os.Stat(a.Home.MarketplaceDir()); err != nil {
		t.Fatalf("set true must build immediately: %v", err)
	}
	if ps, _ := a.Verify(); HasErrors(ps) {
		t.Fatalf("%+v", ps)
	}
	if _, err := a.ConfigSet("marketplace", "false", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(a.Home.MarketplaceDir()); err != nil {
		t.Fatal("set false must not delete marketplace/")
	}
	if v, _ := a.ConfigGet("marketplace"); v != "false" {
		t.Fatalf("got %q", v)
	}
}

func TestConfigMaxFileSize(t *testing.T) {
	a, _ := newApp(t)
	if v, err := a.ConfigGet("max_file_size"); err != nil || v != "16MiB" {
		t.Fatalf("default max_file_size: %q %v", v, err)
	}
	for _, bad := range []string{"0", "512KB", "65MB", "1.5MB", "lots"} {
		if _, err := a.ConfigSet("max_file_size", bad, yes); err == nil {
			t.Errorf("max_file_size %q accepted", bad)
		}
	}
	// Lowering it needs no human and works in an agent.
	inAgent(a)
	if old, err := a.ConfigSet("max_file_size", "8MB", nil); err != nil || old != "16MiB" {
		t.Fatalf("lowering inside an agent: %q %v", old, err)
	}
	if v, _ := a.ConfigGet("max_file_size"); v != "8MiB" {
		t.Fatalf("got %q", v)
	}
	// Any raise is refused in an agent, even back to the default.
	called := false
	confirm := func(string, string) error { called = true; return nil }
	if _, err := a.ConfigSet("max_file_size", "16MiB", confirm); err == nil || !strings.Contains(err.Error(), "inside an agent") {
		t.Fatalf("raising inside an agent: %v", err)
	}
	if called {
		t.Fatal("the prompt ran inside an agent")
	}
	if _, err := a.ConfigSet("max_file_size", "4MiB", nil); err != nil {
		t.Fatalf("further lowering inside an agent: %v", err)
	}

	// Outside an agent, raising above the default needs the terminal prompt.
	a2, _ := newApp(t)
	if _, err := a2.ConfigSet("max_file_size", "32MB", nil); err == nil {
		t.Fatal("raising above the default without a confirmer")
	}
	asked := 0
	if old, err := a2.ConfigSet("max_file_size", "32MB", func(string, string) error { asked++; return nil }); err != nil || old != "16MiB" || asked != 1 {
		t.Fatalf("raise above the default: %q %v %d", old, err, asked)
	}
	if v, _ := a2.ConfigGet("max_file_size"); v != "32MiB" {
		t.Fatalf("got %q", v)
	}
	// Lowering a value that is still above the default is not a human step.
	inAgent(a2)
	if old, err := a2.ConfigSet("max_file_size", "24MiB", nil); err != nil || old != "32MiB" {
		t.Fatalf("lowering above the default inside an agent: %q %v", old, err)
	}
}
