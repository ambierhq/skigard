// Package cli is skigard's command-line front end. It is a thin layer over
// internal/core: parse flags, call a workflow, print the result.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/ambierhq/skigard/internal/core"
	"github.com/ambierhq/skigard/internal/scan"
	"github.com/ambierhq/skigard/internal/store"
	"github.com/ambierhq/skigard/internal/term"
	"github.com/ambierhq/skigard/internal/util"
)

// testAppHook is set only from tests (unexported, so no flag or env can reach
// it). It must never touch the confirmation path.
var testAppHook func(*core.App)

// Version is set at build time with -ldflags "-X .../internal/cli.Version=...".
var Version = "dev"

type command struct {
	name, args, summary string
	run                 func(c *ctx, args []string) error
}

type ctx struct {
	app  *core.App
	out  io.Writer
	errw io.Writer
	home string
	json bool
	ctx  context.Context
}

var commands []command

func init() {
	commands = []command{
		{"init", "[--git] [--no-skills]", "create the skigard home directory and install the bundled skigard skill", cmdInit},
		{"detect", "[--all]", "list agent harnesses found on this machine", cmdDetect},
		{"add", "SOURCE [--skill N | --all] [--mode strict|auto] [--threshold N] [--review] [--force-install] [--quarantine-only] [--no-install]", "fetch, scan, score and (per mode) install a skill; --quarantine-only stops after the scan, --no-install approves without installing", cmdAdd},
		{"scan", "NAME|PATH [--format text|json|sarif]", "scan a skill", cmdScan},
		{"review", "NAME [--harness ID | --manual]", "have an agent harness review a quarantined skill (advisory)", cmdReview},
		{"diff", "NAME", "show quarantined changes against the approved version", cmdDiff},
		{"approve", "NAME", "HUMAN ONLY: approve a quarantined skill", cmdApprove},
		{"edit", "NAME", "copy an approved skill into quarantine as an editable working copy (skills/ stays untouched)", cmdEdit},
		{"adopt", "NAME [--review] [--mode strict|auto] [--threshold N]", "finalize your edit of an approved skill (from `edit`, or made in place): scan and score it, then approve automatically in auto mode when it clears the threshold, else leave it for a human `approve`", cmdAdopt},
		{"merge", "NAME [--pick | --with HARNESS] [--note TEXT]", "merge the new upstream version of an edited skill into your local copy (staged in quarantine)", cmdMerge},
		{"reject", "NAME", "delete a quarantined skill", cmdReject},
		{"rename", "OLD NEW", "rename an approved skill in place, keeping its hash and approval and moving its installs and plugin membership (refused inside an agent; no prompt)", cmdRename},
		{"update", "[NAME...]", "re-fetch approved skills; changes go to quarantine", cmdUpdate},
		{"install", "NAME... | --plugin P", "install approved skills into harnesses", cmdInstall},
		{"uninstall", "[NAME...]", "remove skills installed by skigard", cmdUninstall},
		{"sync", "[--installed]", "install every approved skill into the default harnesses; --installed only refreshes the installs skigard already made (creates none)", cmdSync},
		{"config", "get [KEY] | set KEY VALUE", "read or change mode, threshold, auto_review, review_harness, marketplace, install_on_add and max_file_size (turning mode, threshold or install_on_add on, or raising max_file_size above 16MiB, is human only)", cmdConfig},
		{"verify", "[--strict] [--require-human]", "check lock, store, installs and marketplace if built (CI-friendly)", cmdVerify},
		{"lock", "upgrade|protect [NAME...]", "upgrade lock entries to hash version 2 (only if the old hash still matches)", cmdLock},
		{"init-ci", "[--version X.Y.Z] [--action-sha SHA]", "write a GitHub workflow that runs skigard verify", cmdInitCI},
		{"list", "", "list approved and quarantined skills", cmdList},
		{"show", "NAME", "print a skill's SKILL.md and file list", cmdShow},
		{"status", "", "summary of this home", cmdStatus},
		{"doctor", "", "check the environment", cmdDoctor},
		{"stats", "--tokens", "estimate the context cost of approved skills", cmdStats},
		{"allow", "add SOURCE|SKILL RULE... --reason R | list | remove SOURCE [RULE...]", "HUMAN ONLY: stop reporting medium/low scanner rules for one source", cmdAllow},
		{"plugin", "create|delete|add|remove|show|list", "manage plugins (groups of approved skills)", cmdPlugin},
		{"marketplace", "build|check", "optional: build or check a Claude/OMP marketplace for publishing plugins", cmdMarketplace},
		{"harness", "list|add", "inspect or extend the harness registry", cmdHarness},
		{"rules", "", "list scanner rules", cmdRules},
		{"migrate", "--from-skm PATH", "import approved skills from an skm repository", cmdMigrate},
		{"completion", "bash|zsh|fish|powershell", "print a shell completion script", cmdCompletion},
		{"version", "", "print the version", cmdVersion},
	}
}

// Run executes skigard and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || isHelp(args[0]) || (args[0] == "help" && len(args) == 1) {
		usage(stdout)
		return util.ExitOK
	}
	if args[0] == "help" { // `skigard help CMD [SUB]` is `skigard CMD [SUB] -h`
		return Run(append(append([]string{}, args[1:]...), "-h"), stdout, stderr)
	}
	if args[0] == "-v" || args[0] == "--version" {
		fmt.Fprintln(stdout, "skigard", Version)
		return util.ExitOK
	}
	var cmd *command
	for i := range commands {
		if commands[i].name == args[0] {
			cmd = &commands[i]
		}
	}
	if cmd == nil {
		fmt.Fprintf(stderr, "skigard: unknown command %q\n\n", args[0])
		usage(stderr)
		return util.ExitUsage
	}
	c := &ctx{out: stdout, errw: stderr}
	cx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	c.ctx = cx
	if err := cmd.run(c, args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return util.ExitOK
		}
		fmt.Fprintf(stderr, "skigard: %s\n", util.Clean(err.Error()))
		return util.CodeOf(err)
	}
	return util.ExitOK
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "skigard "+Version+": a safer way to manage agent skills")
	fmt.Fprintln(w, "\nUsage: skigard COMMAND [ARGS]\n\nCommands:")
	for _, c := range commands {
		fmt.Fprintf(w, "  %-12s %s\n", c.name, c.summary)
	}
	fmt.Fprintln(w, "\nTypical flow:  add (fetch, scan, score, install if it clears your threshold)")
	fmt.Fprintln(w, "Step by step:  add --quarantine-only -> review -> approve (in a real terminal) -> install")
	fmt.Fprintln(w, "Run `skigard COMMAND -h` (or `skigard help COMMAND`) for a command's flags and subcommands. Home: $SKIGARD_HOME or ~/.config/skigard.")
}

// flags creates a FlagSet with the flags every command shares.
// setFlags names the flags the user typed (flag.Visit), so defaults are not mistaken for choices.
func setFlags(fs *flag.FlagSet) map[string]bool {
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	return set
}

// conflicts returns the first of names that was typed, or "".
func conflicts(set map[string]bool, names ...string) string {
	for _, n := range names {
		if set[n] {
			return n
		}
	}
	return ""
}

func (c *ctx) flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet("skigard "+name, flag.ContinueOnError)
	// -h/--help prints usage to stdout; a parse error prints the message and
	// the usage to stderr. flag writes the error before it calls Usage.
	failed := false
	fs.SetOutput(&errSink{w: c.errw, seen: &failed})
	fs.Usage = func() {
		w := c.out
		if failed {
			w = c.errw
		}
		c.flagUsage(fs, w)
	}
	fs.StringVar(&c.home, "home", "", "skigard home directory (default $SKIGARD_HOME, ~/.config/skigard, or %APPDATA%\\skigard on Windows)")
	fs.BoolVar(&c.json, "json", false, "machine-readable output")
	return fs
}

// errSink records that flag reported a parse error.
type errSink struct {
	w    io.Writer
	seen *bool
}

func (e *errSink) Write(p []byte) (int, error) {
	*e.seen = true
	return e.w.Write(p)
}

// flagUsage prints a command's usage line, summary and flags (with the
// subcommand list for a group) to w.
func (c *ctx) flagUsage(fs *flag.FlagSet, w io.Writer) {
	line, summary := usageFor(fs.Name())
	fmt.Fprintf(w, "Usage: %s\n\n", line)
	if summary != "" {
		fmt.Fprintf(w, "%s.\n\n", capitalise(summary))
	}
	fmt.Fprintln(w, "Flags:")
	out := fs.Output()
	fs.SetOutput(w)
	fs.PrintDefaults()
	fs.SetOutput(out)
	if name := strings.TrimPrefix(fs.Name(), "skigard "); groups[name] != nil {
		fmt.Fprintln(w)
		c.groupUsage(w, name)
	}
}

// parse allows flags and positional arguments in any order.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return pos, nil
		}
		pos = append(pos, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

// open builds the App once flags are parsed.
func (c *ctx) open() error {
	h, err := store.Resolve(c.home)
	if err != nil {
		return err
	}
	c.app = core.New(h, Version, c.out, c.errw)
	c.app.Style = c.style(false)
	if !c.json && c.errw == io.Writer(os.Stderr) && term.StderrIsTerminal(os.Getenv) {
		c.app.ReviewProgress = c.reviewProgress
	}
	if testAppHook != nil {
		testAppHook(c.app)
	}
	return nil
}

// reviewProgress shows a spinner with the elapsed time while a reviewer runs,
// so a slow model call is visibly alive. It writes to stderr only.
func (c *ctx) reviewProgress(skill, harness string) func() {
	label := fmt.Sprintf("reviewing %s with %s (this can take a minute or two)", util.Clean(skill), util.Clean(harness))
	sp := term.StartSpinner(c.errw, label)
	return func() {
		took := sp.Stop()
		fmt.Fprintf(c.errw, "review finished in %s\n", term.Elapsed(took))
	}
}

func (c *ctx) printJSON(v any) error {
	enc := json.NewEncoder(c.out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// style is the output style for human-readable text: colours only on a real
// terminal, never with --json, --plain or NO_COLOR, so pipes and files stay plain.
func (c *ctx) style(plain bool) term.Style {
	if plain || c.json || c.out != io.Writer(os.Stdout) {
		return term.Style{}
	}
	return term.Style{On: term.Enabled(os.Stdout, os.Getenv)}
}

// writeScan prints a scan report, styled on a terminal and as plain text otherwise.
func (c *ctx) writeScan(r *scan.Report) {
	opt := c.scanOptions(false)
	if st := c.style(false); st.On {
		scan.WriteStyledOpts(c.out, r, st, opt)
		return
	}
	scan.WriteTextOpts(c.out, r, opt)
}

// scanOptions is how scan findings are laid out: the terminal width when stdout is one, else 100
// columns, and every finding only when all is set.
func (c *ctx) scanOptions(all bool) scan.RenderOptions {
	opt := scan.RenderOptions{All: all, Width: term.DefaultWidth}
	if c.out == io.Writer(os.Stdout) {
		opt.Width = term.Width(os.Stdout)
	}
	return opt
}

// nextSteps prints the dim "next:" hint used after every command that leaves a skill in quarantine:
// the first step follows the label, the rest are aligned under it. lead is printed before it ("\n"
// for a blank line), indent is put before every line.
func (c *ctx) nextSteps(lead, indent string, steps ...string) {
	st := c.style(false)
	var b strings.Builder
	b.WriteString(lead)
	for i, s := range steps {
		if i == 0 {
			b.WriteString(indent + st.Dim("next:") + " " + s + "\n")
		} else {
			b.WriteString(indent + "      " + s + "\n")
		}
	}
	fmt.Fprint(c.out, b.String())
}

func (c *ctx) printf(format string, args ...any) { fmt.Fprintf(c.out, format, args...) }

func split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func needArgs(pos []string, n int, usage string) error {
	if len(pos) < n {
		return util.Errf("usage: skigard %s", usage)
	}
	return nil
}
