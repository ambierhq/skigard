package core

import (
	"strconv"

	"github.com/ambierhq/skigard/internal/review"
	"github.com/ambierhq/skigard/internal/store"
	"github.com/ambierhq/skigard/internal/util"
)

// ConfigKeys are the settings `config get|set` manages.
var ConfigKeys = []string{"mode", "threshold", "auto_review", "review_harness", "marketplace", "install_on_add", "max_file_size"}

// configKeyList is the list of keys in "unknown setting" errors.
const configKeyList = "mode, threshold, auto_review, review_harness, marketplace, install_on_add or max_file_size"

// ConfigGet returns the effective value of a setting, as text.
func (a *App) ConfigGet(key string) (string, error) {
	man, err := store.LoadManifest(a.Home)
	if err != nil {
		return "", err
	}
	switch key {
	case "mode":
		return man.Settings.EffectiveMode(), nil
	case "threshold":
		return strconv.Itoa(man.Settings.EffectiveThreshold()), nil
	case "auto_review":
		return strconv.FormatBool(man.Settings.EffectiveAutoReview()), nil
	case "review_harness":
		return a.DefaultReviewHarness(man.Settings), nil
	case "marketplace":
		return strconv.FormatBool(man.Settings.EffectiveMarketplace()), nil
	case "install_on_add":
		return strconv.FormatBool(man.Settings.EffectiveInstallOnAdd()), nil
	case "max_file_size":
		return store.FormatByteSize(man.Settings.EffectiveMaxFileSize()), nil
	}
	return "", util.Errf("unknown setting %q (want %s)", util.Clean(key), configKeyList)
}

// ConfigSet changes a setting. Changing mode or threshold decides how much an
// agent may install on its own, so it needs a human: it is refused inside an
// agent and requires confirm (the terminal prompt) to succeed. install_on_add is
// the same when set to true; set to false it only narrows and needs no human.
func (a *App) ConfigSet(key, value string, confirm Confirmer) (old string, err error) {
	unlock, err := a.Home.Lock()
	if err != nil {
		return "", err
	}
	defer unlock()
	if err := a.Home.Init(); err != nil {
		return "", err
	}
	man, err := store.LoadManifest(a.Home)
	if err != nil {
		return "", err
	}
	s := &man.Settings
	human := false
	switch key {
	case "mode":
		if value != store.ModeStrict && value != store.ModeAuto {
			return "", util.Errf("mode must be strict or auto")
		}
		old, human = s.EffectiveMode(), true
	case "threshold":
		n, perr := strconv.Atoi(value)
		if perr != nil || n < 1 || n > 10 {
			return "", util.Errf("threshold must be a number from 1 to 10")
		}
		old, human = strconv.Itoa(s.EffectiveThreshold()), true
	case "auto_review":
		b, perr := strconv.ParseBool(value)
		if perr != nil {
			return "", util.Errf("auto_review must be true or false")
		}
		old = strconv.FormatBool(s.EffectiveAutoReview())
		value = strconv.FormatBool(b)
	case "marketplace":
		b, perr := strconv.ParseBool(value)
		if perr != nil {
			return "", util.Errf("marketplace must be true or false")
		}
		old = strconv.FormatBool(s.EffectiveMarketplace())
		value = strconv.FormatBool(b)
	case "install_on_add":
		b, perr := strconv.ParseBool(value)
		if perr != nil {
			return "", util.Errf("install_on_add must be true or false")
		}
		old, human = strconv.FormatBool(s.EffectiveInstallOnAdd()), b
		value = strconv.FormatBool(b)
	case "max_file_size":
		n, perr := store.ParseByteSize(value)
		if perr != nil {
			return "", util.Errf("max_file_size: %v", perr)
		}
		if err := store.ValidateMaxFileSize(n); err != nil {
			return "", util.Errf("%v", err)
		}
		cur := s.EffectiveMaxFileSize()
		old = store.FormatByteSize(cur)
		if n > cur {
			// An agent may only narrow what it can ingest; raising the limit is a
			// human step, and above the default it needs the terminal prompt too.
			if v, ok := a.agentVar(); ok {
				return "", util.Policyf("refusing to raise max_file_size to %s: this looks like it is running inside an agent harness (%s). Raising max_file_size is a human step: run `skigard config set max_file_size %s` in a normal terminal", store.FormatByteSize(n), v, store.FormatByteSize(n))
			}
		}
		// Raising above the default is a human step; lowering, even to a value
		// still above the default, only narrows and needs no prompt.
		human = n > store.DefaultMaxFileSize && n > cur
		value = strconv.FormatInt(n, 10)
	case "review_harness":
		// "auto" clears the saved choice so the first detected reviewer is used again.
		old = a.DefaultReviewHarness(*s)
		if value != "auto" {
			if _, ok := review.TemplateFor(value); !ok {
				return "", util.Errf("review_harness must be auto or a harness that can review (see `skigard review --list`)")
			}
		}
	default:
		return "", util.Errf("unknown setting %q (want %s)", util.Clean(key), configKeyList)
	}
	if human {
		if v, ok := a.agentVar(); ok {
			return "", util.Policyf("refusing to change %s: this looks like it is running inside an agent harness (%s). Changing %s is a human step: run `skigard config set %s %s` in a normal terminal", key, v, key, key, value)
		}
		if confirm == nil {
			return "", util.Errf("config set %s needs an interactive confirmation", key)
		}
		if err := confirm("Change setting "+key+": "+old+" -> "+value+"\n("+confirmWhy(key)+")", key); err != nil {
			return "", err
		}
	}
	switch key {
	case "mode":
		s.Mode = value
	case "threshold":
		s.Threshold, _ = strconv.Atoi(value)
	case "review_harness":
		s.ReviewHarness = value
		if value == "auto" {
			s.ReviewHarness = ""
		}
	case "auto_review":
		on := value == "true"
		s.AutoReview = &on
	case "marketplace":
		on := value == "true"
		s.Marketplace = &on
	case "install_on_add":
		on := value == "true"
		s.InstallOnAdd = &on
	case "max_file_size":
		n, _ := strconv.ParseInt(value, 10, 64) // validated and normalised above
		s.MaxFileSize = store.ByteSize(n)
	}
	if err := s.Validate(); err != nil {
		return "", util.Errf("%v", err)
	}
	if err := store.SaveManifest(a.Home, man); err != nil {
		return "", err
	}
	if key == "marketplace" && value == "true" {
		// Build now so verify passes right away. The setting is saved either way; a failed build is reported.
		if err := a.marketplaceBuild(); err != nil {
			return old, util.Errf("marketplace is now enabled, but the build failed: %v; fix it and run: skigard marketplace build", err)
		}
	}
	return old, nil
}

// confirmWhy says what a human is confirming, for the prompt.
func confirmWhy(key string) string {
	switch key {
	case "install_on_add":
		return "this decides whether `skigard add` installs into your agents"
	case "max_file_size":
		return "this decides the largest single file skigard will ingest and scan"
	}
	return "this decides what `skigard add` may install without asking you"
}
