package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeHarness(t *testing.T, home string) string {
	t.Helper()
	fake := filepath.Join(home, "..", "fakehome")
	if err := os.MkdirAll(filepath.Join(fake, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	return fake
}

func TestInitInstallsBundledSkill(t *testing.T) {
	home := filepath.Join(t.TempDir(), "h")
	fake := fakeHarness(t, home)
	code, out, errb := run(t, home, "init")
	if code != 0 || !strings.Contains(out, `installed bundled skill "skigard"`) {
		t.Fatalf("init: code %d\nout: %s\nerr: %s", code, out, errb)
	}
	if _, err := os.Stat(filepath.Join(fake, ".claude", "skills", "skigard", "SKILL.md")); err != nil {
		t.Fatalf("not installed: %v", err)
	}
	lock, err := os.ReadFile(filepath.Join(home, "skigard.lock"))
	if err != nil || !strings.Contains(string(lock), `mode = "auto"`) {
		t.Fatalf("lock: %v\n%s", err, lock)
	}
	if code, out, _ := run(t, home, "verify"); code != 0 {
		t.Fatalf("verify: %d\n%s", code, out)
	}
	// A second init on an existing home never reinstalls it.
	run(t, home, "uninstall", "skigard")
	if _, out, _ := run(t, home, "init"); strings.Contains(out, "bundled") {
		t.Fatalf("second init touched the bundled skill: %s", out)
	}
}

func TestInitNoSkills(t *testing.T) {
	home := filepath.Join(t.TempDir(), "h")
	fake := fakeHarness(t, home)
	if code, out, _ := run(t, home, "init", "--no-skills"); code != 0 || strings.Contains(out, "bundled") {
		t.Fatalf("init --no-skills: %d %s", code, out)
	}
	if _, err := os.Stat(filepath.Join(fake, ".claude", "skills", "skigard")); err == nil {
		t.Fatal("installed despite --no-skills")
	}
}

func TestInitWithoutHarnessSkipsBundledSkill(t *testing.T) {
	home := filepath.Join(t.TempDir(), "h")
	code, out, _ := run(t, home, "init")
	if code != 0 || !strings.Contains(out, "not installed: no agent harness detected") {
		t.Fatalf("init: %d %s", code, out)
	}
	if _, out, _ := run(t, home, "list"); strings.Contains(out, "quarantine") || strings.Contains(out, "approved") {
		t.Fatalf("a skill was left behind: %s", out)
	}
}
