package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ambierhq/skigard/internal/util"
)

// userSkillDir is where the harness added by addHarness installs user-scope skills (see isolateUserHome).
func userSkillDir(home string) string {
	return filepath.Join(home, "..", "fakehome", ".mine", "skills")
}

func TestAddNoInstall(t *testing.T) {
	home := filepath.Join(t.TempDir(), "h")
	run(t, home, "init", "--no-skills")
	addHarness(t, home)
	src := mkSkill(t, "hello\n")

	code, out, errs := run(t, home, "add", src, "--skill", "demo", "--no-install")
	if code != 0 || !strings.Contains(out, `approved "demo" (not installed: --no-install)`) || !strings.Contains(out, "skigard install demo --scope project --project DIR") {
		t.Fatalf("add --no-install: %d %s %s", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(userSkillDir(home), "demo")); err == nil {
		t.Fatal("--no-install installed the skill")
	}
	if code, _, errs = run(t, home, "verify"); code != 0 {
		t.Fatalf("verify: %d %s", code, errs)
	}
	if code, out, _ = run(t, home, "list"); code != 0 || !strings.Contains(out, "demo") {
		t.Fatalf("list: %s", out)
	}

	// JSON: approved, nothing installed.
	src2 := mkSkill(t, "other\n")
	code, out, errs = run(t, home, "add", src2, "--skill", "demo", "--no-install", "--json", "--force")
	if code != 0 || !strings.Contains(out, `"decision": "approved"`) || !strings.Contains(out, `"installed": []`) {
		t.Fatalf("json: %d %s %s", code, out, errs)
	}
}

func TestAddNoInstallWithoutHarness(t *testing.T) {
	home := filepath.Join(t.TempDir(), "h")
	run(t, home, "init", "--no-skills")
	src := mkSkill(t, "hello\n")
	if code, out, errs := run(t, home, "add", src, "--skill", "demo", "--no-install"); code != 0 || !strings.Contains(out, "approved") {
		t.Fatalf("no harness: %d %s %s", code, out, errs)
	}
}

func TestAddNoInstallConflicts(t *testing.T) {
	home := filepath.Join(t.TempDir(), "h")
	run(t, home, "init", "--no-skills")
	addHarness(t, home)
	src := mkSkill(t, "hello\n")
	for _, extra := range [][]string{
		{"--to", "mine"}, {"--scope", "project"}, {"--project", "/tmp"}, {"--copy"}, {"--include-unverified"}, {"--force-install"},
	} {
		args := append([]string{"add", src, "--skill", "demo", "--no-install"}, extra...)
		if code, _, errs := run(t, home, args...); code != util.ExitUsage || !strings.Contains(errs, "--no-install cannot be combined") {
			t.Fatalf("%v: %d %s", extra, code, errs)
		}
	}
}

func TestAddInstallOnAddOff(t *testing.T) {
	home := filepath.Join(t.TempDir(), "h")
	run(t, home, "init", "--no-skills")
	addHarness(t, home)
	if code, _, errs := run(t, home, "config", "set", "install_on_add", "false"); code != 0 {
		t.Fatalf("config set: %d %s", code, errs)
	}
	src := mkSkill(t, "hello\n")
	// The install flags are ignored with a note; the skill is approved, not installed.
	code, out, errs := run(t, home, "add", src, "--skill", "demo", "--to", "mine")
	if code != 0 || !strings.Contains(out, `approved "demo" (not installed: install_on_add is off)`) || !strings.Contains(errs, "install_on_add is off; not installing. Use `skigard install ...`") {
		t.Fatalf("off: %d out=%s err=%s", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(userSkillDir(home), "demo")); err == nil {
		t.Fatal("install_on_add off installed the skill")
	}
	if code, out, _ := run(t, home, "config", "get"); code != 0 || !strings.Contains(out, "install_on_add = false") {
		t.Fatalf("config get: %s", out)
	}
	if code, out, _ := run(t, home, "config", "get", "install_on_add"); code != 0 || strings.TrimSpace(out) != "false" {
		t.Fatalf("config get single: %q", out)
	}
}

func TestConfigInstallOnAddNeedsHuman(t *testing.T) {
	home := filepath.Join(t.TempDir(), "h")
	run(t, home, "init", "--no-skills")
	if code, out, _ := run(t, home, "config", "get"); code != 0 || !strings.Contains(out, "install_on_add = true") {
		t.Fatalf("default: %s", out)
	}
	// Turning it on is refused in an agent, before any prompt.
	if code, _, errs := runAgent(t, home, "config", "set", "install_on_add", "true"); code != util.ExitPolicy || !strings.Contains(errs, "inside an agent") {
		t.Fatalf("agent set true: %d %s", code, errs)
	}
	// Turning it off needs no human, even in an agent.
	if code, _, errs := runAgent(t, home, "config", "set", "install_on_add", "false"); code != 0 {
		t.Fatalf("agent set false: %d %s", code, errs)
	}
}

func TestSyncInstalled(t *testing.T) {
	home := filepath.Join(t.TempDir(), "h")
	run(t, home, "init", "--no-skills")
	addHarness(t, home)
	if code, out, errs := run(t, home, "sync", "--installed"); code != 0 || !strings.Contains(out, "nothing is installed") {
		t.Fatalf("empty: %d %s %s", code, out, errs)
	}
	for _, extra := range [][]string{
		{"--to", "mine"}, {"--scope", "project"}, {"--project", "/tmp"}, {"--copy"}, {"--include-unverified"},
	} {
		args := append([]string{"sync", "--installed"}, extra...)
		if code, _, errs := run(t, home, args...); code != util.ExitUsage || !strings.Contains(errs, "--installed cannot be combined") {
			t.Fatalf("%v: %d %s", extra, code, errs)
		}
	}
	src := mkSkill(t, "hello\n")
	if code, out, errs := run(t, home, "add", src, "--skill", "demo", "--to", "mine"); code != 0 {
		t.Fatalf("add: %d %s %s", code, out, errs)
	}
	if code, out, errs := run(t, home, "sync", "--installed"); code != 0 || !strings.Contains(out, "installed demo") {
		t.Fatalf("refresh: %d %s %s", code, out, errs)
	}
}
