package core

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/ambierhq/skigard/internal/harness"
	"github.com/ambierhq/skigard/internal/hash"
	"github.com/ambierhq/skigard/internal/skill"
	"github.com/ambierhq/skigard/internal/store"
	"github.com/ambierhq/skigard/internal/util"
)

// RenameResult is the outcome of `rename`.
type RenameResult struct {
	Old      string           `json:"old"`
	New      string           `json:"new"`
	Installs []RenamedInstall `json:"installs"`
	Plugins  []string         `json:"plugins,omitempty"`
	// SkillName is the frontmatter name in SKILL.md when it differs from New: rename never
	// rewrites SKILL.md (that would change the content hash), so agents still see this name.
	SkillName string   `json:"skill_md_name,omitempty"`
	Warnings  []string `json:"warnings,omitempty"`
}

// RenamedInstall is one install record of the skill after the rename.
type RenamedInstall struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Mode  string `json:"mode"`
	Moved bool   `json:"moved"` // the link or copy now lives at To
}

// installMove is the planned change for one install record.
type installMove struct {
	idx      int // index in state.Installs
	from, to string
	action   string // "link", "copy" or "" (record only)
	unlink   bool   // remove the old symlink (it still points at skills/OLD)
	target   string // what the old symlink pointed at, to put it back on rollback
}

// Rename gives an approved skill a new name in place. It is not an approval: the
// content hash, exec set, approval record, scan and review verdicts and upstream_hash
// are carried over unchanged, and SKILL.md is not touched. It moves skills/OLD,
// reviews/OLD, the lock entry, every install skigard recorded and plugin membership,
// then rebuilds marketplace/ when settings.marketplace is on. The rebuild runs after the
// lock is committed: a failed rebuild is a warning, the rename stands, and
// `skigard marketplace build` fixes it. It is refused inside an agent because it moves
// live installs; it needs no confirmation.
func (a *App) Rename(oldName, newName string) (*RenameResult, error) {
	if v, ok := a.agentVar(); ok {
		return nil, util.Policyf("refusing to rename: this looks like it is running inside an agent harness (%s). Renaming moves live installs: run `skigard rename %s %s` in a normal terminal", v, oldName, newName)
	}
	unlock, err := a.Home.Lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	return a.rename(oldName, newName)
}

// CheckNewSkillName validates a name a skill is about to be stored under: a safe
// path component (util.CheckName) and a valid skill name (skill.ValidName).
func CheckNewSkillName(n string) error {
	if err := util.CheckName(n); err != nil {
		return err
	}
	if !skill.ValidName(n) {
		return util.Errf("invalid skill name %q", n)
	}
	return nil
}

// rename is Rename without the agent check and the home lock; the caller holds the lock.
func (a *App) rename(oldName, newName string) (*RenameResult, error) {
	if err := util.CheckName(oldName); err != nil {
		return nil, err
	}
	if err := CheckNewSkillName(newName); err != nil {
		return nil, err
	}
	if oldName == newName {
		return nil, util.Errf("%q is already called that", oldName)
	}
	lock, err := store.LoadLock(a.Home)
	if err != nil {
		return nil, err
	}
	ls, ok := lock.Get(oldName)
	if !ok {
		return nil, util.Errf("%q is not approved (see: skigard list)", oldName)
	}
	if _, ok := lock.Get(newName); ok {
		return nil, util.Errf("%q is already an approved skill; pick another name", newName)
	}
	if err := a.renameQuarantineFree(oldName, newName); err != nil {
		return nil, err
	}
	oldDir, newDir := a.Home.SkillDir(oldName), a.Home.SkillDir(newName)
	oldRev, newRev := filepath.Join(a.Home.ReviewsDir(), oldName), filepath.Join(a.Home.ReviewsDir(), newName)
	for _, p := range []string{newDir, newRev} {
		if _, err := os.Lstat(p); err == nil {
			return nil, util.Errf("%s already exists; move it away first (it is not an approved skill)", p)
		}
	}
	if fi, err := os.Lstat(oldDir); err != nil || !fi.IsDir() {
		return nil, util.Policyf("%q is missing from skills/; run: skigard verify", oldName)
	}
	if st, err := hash.Check(oldDir, ls.Identity()); err != nil || !st.OK() {
		return nil, util.Policyf("%q does not match its approved hash; refusing to rename. Run `skigard verify` (an intentional in-place edit goes through `skigard adopt %s` first)", oldName, oldName)
	}
	man, err := store.LoadManifest(a.Home)
	if err != nil {
		return nil, err
	}
	stateBytes, err := readOptional(a.Home.InstallsPath())
	if err != nil {
		return nil, err
	}
	st, err := harness.LoadState(a.Home.InstallsPath())
	if err != nil {
		return nil, err
	}
	res := &RenameResult{Old: oldName, New: newName, Installs: []RenamedInstall{}}
	moves, err := a.planInstallMoves(st, ls, oldName, newName, res)
	if err != nil {
		return nil, err
	}

	// Filesystem first, files that point at it last: a crash part-way leaves a lock that
	// still names OLD while skills/NEW exists, which `skigard verify` reports.
	var undo []func() error
	fail := func(step string, cause error) (*RenameResult, error) {
		var left []string
		for i := len(undo) - 1; i >= 0; i-- {
			if err := undo[i](); err != nil {
				left = append(left, util.Clean(err.Error()))
			}
		}
		if len(left) > 0 {
			return nil, util.Errf("rename %s -> %s failed while %s: %v; rolling back also failed (%s). The lock still names %q: run `skigard verify` and fix what it reports", oldName, newName, step, cause, strings.Join(left, "; "), oldName)
		}
		return nil, util.Errf("rename %s -> %s failed while %s: %v; everything was rolled back and %q is unchanged", oldName, newName, step, cause, oldName)
	}
	if err := mustNotExist(newDir); err != nil {
		return fail("moving skills/"+oldName, err)
	}
	if err := os.Rename(oldDir, newDir); err != nil {
		return fail("moving skills/"+oldName, err)
	}
	undo = append(undo, func() error { return os.Rename(newDir, oldDir) })
	if isDir(oldRev) {
		if err := mustNotExist(newRev); err != nil {
			return fail("moving reviews/"+oldName, err)
		}
		if err := os.Rename(oldRev, newRev); err != nil {
			return fail("moving reviews/"+oldName, err)
		}
		undo = append(undo, func() error { return os.Rename(newRev, oldRev) })
	}
	for _, m := range moves {
		switch m.action {
		case harness.ModeSymlink:
			if err := os.Symlink(newDir, m.to); err != nil {
				return fail("linking "+m.to, err)
			}
			undo = append(undo, func() error { return os.Remove(m.to) })
			if m.unlink {
				// Re-check the link right before removing it: only a link that still resolves to skills/OLD goes.
				if raw, abs, err := linkTarget(m.from); err != nil || abs != filepath.Clean(oldDir) || raw != m.target {
					return fail("re-checking "+m.from, fmt.Errorf("it changed after planning"))
				}
				if err := os.Remove(m.from); err != nil {
					return fail("removing "+m.from, err)
				}
				undo = append(undo, func() error { return os.Symlink(m.target, m.from) })
			}
		case harness.ModeCopy:
			// Re-run the ownership check right before the move: the copy must still match the approved hash.
			if hs, err := hash.Check(m.from, ls.Identity()); err != nil || !hs.OK() {
				return fail("re-checking "+m.from, fmt.Errorf("it changed after planning"))
			}
			if err := mustNotExist(m.to); err != nil {
				return fail("moving "+m.from, err)
			}
			if err := os.Rename(m.from, m.to); err != nil {
				return fail("moving "+m.from, err)
			}
			undo = append(undo, func() error { return os.Rename(m.to, m.from) })
		}
	}

	for _, m := range moves {
		r := &st.Installs[m.idx]
		r.Name, r.Path, r.Store = newName, m.to, newDir
		res.Installs = append(res.Installs, RenamedInstall{From: m.from, To: m.to, Mode: r.Mode, Moved: m.action != ""})
	}
	if len(moves) > 0 {
		if err := st.Save(a.Home.InstallsPath()); err != nil {
			return fail("writing installs.json", err)
		}
		undo = append(undo, restoreFile(a.Home.InstallsPath(), stateBytes, 0o600))
	}
	if res.Plugins = renameInPlugins(man, oldName, newName); len(res.Plugins) > 0 {
		manBytes, err := readOptional(a.Home.ManifestPath())
		if err != nil {
			return fail("reading skigard.toml", err)
		}
		if err := store.SaveManifest(a.Home, man); err != nil {
			return fail("writing skigard.toml", err)
		}
		undo = append(undo, restoreFile(a.Home.ManifestPath(), manBytes, 0o644))
	}
	// The lock is the commit point. Only the name and the record path change.
	ls.Name = newName
	if ls.Review != nil {
		if rest, ok := strings.CutPrefix(ls.Review.Record, "reviews/"+oldName+"/"); ok {
			ls.Review.Record = "reviews/" + newName + "/" + rest
		}
	}
	if err := lock.Save(a.Home); err != nil {
		return fail("writing skigard.lock", err)
	}

	if m, _ := skill.Read(newDir); m != nil && m.Name != newName {
		res.SkillName = m.Name
	}
	if len(res.Plugins) > 0 && !man.Settings.EffectiveMarketplace() && isDir(a.Home.MarketplaceDir()) {
		res.Warnings = append(res.Warnings, "marketplace/ exists but settings.marketplace is off, so it was not rebuilt; run: skigard marketplace build")
	}
	// After the lock commit: a failed rebuild is a warning and the rename stands (see syncMarketplace).
	a.syncMarketplace(man)
	return res, nil
}

// renameQuarantineFree refuses when OLD has anything staged in quarantine (an edit, an
// update or an adoption baseline would be orphaned) or NEW is taken there.
func (a *App) renameQuarantineFree(oldName, newName string) error {
	if meta, err := store.LoadMeta(a.Home, oldName); err == nil && meta.Editing {
		return util.Policyf("%s has an editable working copy in quarantine; run `skigard adopt %s` or `skigard reject %s` first", oldName, oldName, oldName)
	}
	for _, p := range []string{a.Home.MetaPath(oldName), a.Home.QuarantineSkill(oldName), a.Home.BasePath(oldName)} {
		if _, err := os.Lstat(p); err == nil {
			return util.Policyf("%s has a version staged in quarantine; approve, adopt or `skigard reject %s` it first", oldName, oldName)
		}
	}
	for _, p := range []string{a.Home.MetaPath(newName), a.Home.QuarantineSkill(newName), a.Home.BasePath(newName)} {
		if _, err := os.Lstat(p); err == nil {
			return util.Errf("%q is already in quarantine; approve or `skigard reject %s` it first, or pick another name", newName, newName)
		}
	}
	return nil
}

// planInstallMoves checks every install record of OLD and decides what to do with it,
// before anything is changed. A NEW path that already exists next to an install is a
// conflict (an unmanaged skill would be clobbered) and refuses the whole rename.
func (a *App) planInstallMoves(st *harness.State, ls *store.LockSkill, oldName, newName string, res *RenameResult) ([]installMove, error) {
	oldStore := a.Home.SkillDir(oldName)
	var moves []installMove
	for i, r := range st.Installs {
		if r.Name == newName {
			return nil, util.Errf("installs.json still records an install of %q (%s); run `skigard uninstall %s` first", newName, util.Clean(r.Path), newName)
		}
		if r.Name != oldName {
			continue
		}
		dir := filepath.Dir(r.Path)
		m := installMove{idx: i, from: r.Path, to: filepath.Join(dir, newName)}
		warn := func(format string, args ...any) { res.Warnings = append(res.Warnings, fmt.Sprintf(format, args...)) }
		if !isDir(dir) {
			warn("%s is gone (a removed project?); the install record now names %s", util.Clean(dir), newName)
			moves = append(moves, m)
			continue
		}
		if _, err := os.Lstat(m.to); err == nil {
			return nil, util.Errf("%s already exists and is not managed by skigard; move it away or pick another name", util.Clean(m.to))
		}
		fi, lerr := os.Lstat(r.Path)
		switch r.Mode {
		case harness.ModeSymlink:
			m.action = harness.ModeSymlink
			switch {
			case lerr != nil:
				warn("%s was missing; linked %s", util.Clean(r.Path), util.Clean(m.to))
			case fi.Mode()&os.ModeSymlink == 0:
				warn("%s is no longer a symlink; left it alone and linked %s", util.Clean(r.Path), util.Clean(m.to))
			default:
				// The record's Store field is not trusted: only the real target decides.
				raw, abs, err := linkTarget(r.Path)
				if err == nil && abs == filepath.Clean(oldStore) {
					m.unlink, m.target = true, raw
				} else {
					warn("%s points at %s, not at skills/%s; left it alone and linked %s", util.Clean(r.Path), util.Clean(raw), oldName, util.Clean(m.to))
				}
			}
		case harness.ModeCopy:
			if lerr != nil {
				warn("%s was missing; run `skigard install %s` to place it again", util.Clean(r.Path), newName)
				break
			}
			if hs, err := hash.Check(r.Path, ls.Identity()); err != nil || !hs.OK() || !fi.IsDir() {
				warn("%s was changed after install; left it alone (no longer managed by skigard). Run `skigard install %s` to place a fresh copy", util.Clean(r.Path), newName)
				break
			}
			m.action = harness.ModeCopy
		default:
			warn("%s has an unknown install mode %q; record updated only", util.Clean(r.Path), util.Clean(r.Mode))
		}
		if m.action == harness.ModeSymlink && runtime.GOOS == "windows" {
			return nil, util.Errf("%s is a symlink install; reinstall it with --copy before renaming on Windows", util.Clean(r.Path))
		}
		moves = append(moves, m)
	}
	return moves, nil
}

// linkTarget returns the raw target of the symlink at p and that target resolved to an
// absolute, clean path (relative targets are resolved against the link's directory).
func linkTarget(p string) (raw, abs string, err error) {
	fi, err := os.Lstat(p)
	if err != nil {
		return "", "", err
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		return "", "", fmt.Errorf("%s is not a symlink", util.Clean(p))
	}
	if raw, err = os.Readlink(p); err != nil {
		return "", "", err
	}
	abs = raw
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(filepath.Dir(p), abs)
	}
	return raw, filepath.Clean(abs), nil
}

// mustNotExist fails when p exists now. The plan checked it, but another process of the
// same user may have created it since. The remaining window between this check and the
// rename is a same-user local race, outside the threat model (docs/threat-model.md).
func mustNotExist(p string) error {
	if _, err := os.Lstat(p); err == nil {
		return util.Errf("%s appeared after planning; refusing to replace it", util.Clean(p))
	}
	return nil
}

// renameInPlugins replaces OLD with NEW in every plugin and returns the plugins it changed.
func renameInPlugins(man *store.Manifest, oldName, newName string) []string {
	var changed []string
	for pn, p := range man.Plugins {
		if !slices.Contains(p.Skills, oldName) {
			continue
		}
		set := map[string]bool{}
		for _, s := range p.Skills {
			if s == oldName {
				s = newName
			}
			set[s] = true
		}
		p.Skills = keys(set)
		man.Plugins[pn] = p
		changed = append(changed, pn)
	}
	slices.Sort(changed)
	return changed
}

// readOptional reads a file that may not exist (nil, nil).
func readOptional(p string) ([]byte, error) {
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return b, err
}

// restoreFile returns an undo step that puts back the bytes read before a write
// (or removes the file when it did not exist).
func restoreFile(p string, orig []byte, perm os.FileMode) func() error {
	return func() error {
		if orig == nil {
			return os.Remove(p)
		}
		return util.AtomicWrite(p, orig, perm)
	}
}
