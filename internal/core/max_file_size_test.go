package core

import (
	"context"
	"strings"
	"testing"

	"github.com/ambierhq/skigard/internal/scan"
)

// bigSkill writes a skill with one ~10 MiB file, the size of the vendored
// typescript bundle that motivated settings.max_file_size.
func bigSkill(t *testing.T) string {
	t.Helper()
	var sb strings.Builder
	for sb.Len() < 10<<20 {
		sb.WriteString("var x=1,")
	}
	return writeSkill(t, t.TempDir(), "big", map[string]string{"vendor/big.cjs": sb.String()})
}

func hasRule(r *scan.Report, id string) bool {
	for _, f := range r.Findings {
		if f.Rule == id {
			return true
		}
	}
	return false
}

func TestIngestFollowsMaxFileSize(t *testing.T) {
	a, _ := newApp(t)
	src := bigSkill(t)
	// The 16 MiB default ingests and scans the 10 MiB file completely.
	qs := addLocal(t, a, src, AddOpts{Skill: "big"})
	rep := qs[0].Report
	if rep.Coverage != scan.CoverageComplete || hasRule(rep, "SKG-FS-003") {
		t.Fatalf("default limit did not inspect the 10 MiB file: coverage=%s findings=%+v", rep.Coverage, rep.Findings)
	}
	// Lowering the setting is allowed anywhere and rejects the same file.
	if _, err := a.ConfigSet("max_file_size", "8MB", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Add(context.Background(), src, AddOpts{Skill: "big"}); err == nil || !strings.Contains(err.Error(), "file too large") {
		t.Fatalf("8 MiB limit accepted the 10 MiB file: %v", err)
	}
}
