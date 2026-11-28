package core

import (
	"context"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/ambierhq/skigard/internal/store"
	"github.com/ambierhq/skigard/internal/util"
)

// InstallBundled runs a skill that ships inside the binary through the normal add pipeline: quarantine, scan,
// score, then the stored mode and threshold decide. It is never forced, never prompts (strict mode leaves it in
// quarantine for `skigard approve`), and skips the advisory review so init never calls a model provider.
// With no verified agent harness detected it does nothing and says so in the note.
func (a *App) InstallBundled(ctx context.Context, fsys fs.FS, root string) (*AddOutcome, string, error) {
	if _, _, err := a.Targets(InstallOpts{}); err != nil {
		return nil, "no agent harness detected", nil
	}
	if err := a.Home.Init(); err != nil {
		return nil, "", err
	}
	tmp, err := os.MkdirTemp(a.Home.StateDir(), "bundled-")
	if err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(tmp)
	dst := filepath.Join(tmp, path.Base(root))
	err = fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := p[len(root):]
		out := filepath.Join(dst, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		if !d.Type().IsRegular() {
			return util.Errf("bundled skill has a non-regular file: %s", p)
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		return os.WriteFile(out, b, 0o644)
	})
	if err != nil {
		return nil, "", err
	}
	ocs, err := a.AddAndInstall(ctx, dst, AddInstallOpts{SkipReview: true})
	if len(ocs) == 0 {
		return nil, "", err
	}
	return &ocs[0], "", err
}

// HasSkill reports whether the lock already has an approved skill with this name.
func (a *App) HasSkill(name string) bool {
	lock, err := store.LoadLock(a.Home)
	if err != nil {
		return false
	}
	_, ok := lock.Get(name)
	return ok
}
