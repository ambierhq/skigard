package store

import (
	"os"
	"strings"
	"testing"

	"github.com/ambierhq/skigard/internal/safefs"
)

func TestParseByteSize(t *testing.T) {
	good := map[string]int64{
		"16777216": 16 << 20,
		"16MiB":    16 << 20,
		"16MB":     16 << 20, // MB means MiB, on purpose
		"16 mb":    16 << 20,
		"16m":      16 << 20,
		"16384KiB": 16 << 20,
		"1GiB":     1 << 30,
		"1048576":  1 << 20,
		"1048576b": 1 << 20,
		" 64MiB ":  64 << 20,
		"1000000":  1000000,
	}
	for in, want := range good {
		if got, err := ParseByteSize(in); err != nil || got != want {
			t.Errorf("ParseByteSize(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "MiB", "-1MB", "1.5MB", "12x", "1000000by", "999999999999999999999"} {
		if _, err := ParseByteSize(in); err == nil {
			t.Errorf("ParseByteSize(%q) should fail", in)
		}
	}
}

func TestFormatByteSizeRoundTrips(t *testing.T) {
	for _, n := range []int64{1 << 20, 8 << 20, 16 << 20, 16777215, 1000000} {
		s := FormatByteSize(n)
		got, err := ParseByteSize(s)
		if err != nil || got != n {
			t.Errorf("FormatByteSize(%d)=%q read back as %d, %v", n, s, got, err)
		}
	}
	if s := FormatByteSize(16 << 20); s != "16MiB" {
		t.Errorf("whole MiB should print with a unit, got %q", s)
	}
}

func TestValidateMaxFileSize(t *testing.T) {
	for _, n := range []int64{MinMaxFileSize, DefaultMaxFileSize, MaxMaxFileSize} {
		if err := ValidateMaxFileSize(n); err != nil {
			t.Errorf("%d: %v", n, err)
		}
	}
	for _, n := range []int64{0, MinMaxFileSize - 1, MaxMaxFileSize + 1} {
		if err := ValidateMaxFileSize(n); err == nil || !strings.Contains(err.Error(), "between 1 MiB and 64 MiB") {
			t.Errorf("%d: %v", n, err)
		}
	}
	// One file can never fill the whole ingest budget.
	if MaxMaxFileSize*2 > safefs.DefaultLimits().MaxTotalBytes {
		t.Fatalf("max_file_size ceiling %d is not safely below the ingest total %d", MaxMaxFileSize, safefs.DefaultLimits().MaxTotalBytes)
	}
}

func TestSettingsMaxFileSize(t *testing.T) {
	for _, n := range []int64{0, MinMaxFileSize, DefaultMaxFileSize, MaxMaxFileSize} {
		if err := (Settings{MaxFileSize: ByteSize(n)}).Validate(); err != nil {
			t.Errorf("settings.max_file_size=%d: %v", n, err)
		}
	}
	for _, n := range []int64{MinMaxFileSize - 1, MaxMaxFileSize + 1} {
		if err := (Settings{MaxFileSize: ByteSize(n)}).Validate(); err == nil {
			t.Errorf("settings.max_file_size=%d accepted", n)
		}
	}
	if got := (Settings{}).EffectiveMaxFileSize(); got != DefaultMaxFileSize {
		t.Errorf("default = %d, want %d", got, DefaultMaxFileSize)
	}
}

func TestManifestReadsMaxFileSizeForms(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"max_file_size = 16777216\n", "16MiB"},
		{"max_file_size = \"16MiB\"\n", "16MiB"},
		{"max_file_size = \"16MB\"\n", "16MiB"},
		{"max_file_size = \"8MiB\"\n", "8MiB"},
	} {
		h := Home{Root: t.TempDir()}
		if err := os.WriteFile(h.ManifestPath(), []byte("version = 1\n[settings]\n"+tc.body), 0o644); err != nil {
			t.Fatal(err)
		}
		man, err := LoadManifest(h)
		if err != nil {
			t.Fatalf("%s: %v", strings.TrimSpace(tc.body), err)
		}
		if got := FormatByteSize(man.Settings.EffectiveMaxFileSize()); got != tc.want {
			t.Errorf("%s: got %s, want %s", strings.TrimSpace(tc.body), got, tc.want)
		}
	}
	// An out-of-range value is rejected when the file is loaded.
	h := Home{Root: t.TempDir()}
	os.WriteFile(h.ManifestPath(), []byte("version = 1\n[settings]\nmax_file_size = \"512KB\"\n"), 0o644)
	if _, err := LoadManifest(h); err == nil || !strings.Contains(err.Error(), "max_file_size") {
		t.Errorf("out-of-range max_file_size on load: %v", err)
	}
}
