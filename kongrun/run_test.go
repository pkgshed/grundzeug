package kongrun_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alecthomas/kong"

	"github.com/pkgshed/grundzeug/cliapp"
	"github.com/pkgshed/grundzeug/kongrun"
)

// session is what the commands of the test grammar get through the
// bindings of the runner: what they saw, for the test to check.
type session struct {
	greeted   string
	directory string
	context   context.Context //nolint:containedctx // The test checks the context that a command got.
}

// errNoBump is the error of the release command of the test grammar.
var errNoBump = errors.New("nothing to release")

// releaseError is an error that names its exit status and its help.
type releaseError struct{}

func (*releaseError) Error() string { return errNoBump.Error() }
func (*releaseError) Help() string  { return `record a change with "demo greet"` }

type greetCmd struct {
	Name string `arg:"" optional:"" default:"world" help:"Whom to greet."`
}

func (c *greetCmd) Run(ctx context.Context, s *session) error {
	s.greeted = c.Name
	s.context = ctx

	return nil
}

type releaseCmd struct {
	Bump string `arg:"" enum:"major,minor,patch" help:"The bump."`
}

func (*releaseCmd) Run() error {
	return &releaseError{}
}

type newCmd struct {
	Kind   string `short:"k" help:"The kind."`
	Edit   bool   `help:"Edit a draft."`
	Resume bool   `help:"Resume the draft."`
	Reason string `help:"Why nothing is notable."`
	Empty  bool   `help:"Record an empty change."`
}

// Validate rejects options that don't go together.
func (c *newCmd) Validate() error {
	if c.Resume && c.Kind != "" {
		return cliapp.Usagef("--resume takes no --kind")
	}

	return nil
}

// ExcludedFlags leaves out the modes that the given flags rule out.
func (*newCmd) ExcludedFlags(given []string) []string {
	for _, name := range given {
		if name == "edit" || name == "kind" {
			return []string{"resume", "reason", "empty"}
		}
	}

	return nil
}

func (*newCmd) Run() error { return nil }

type grammar struct {
	Directory string           `short:"C" name:"directory" complete:"dirs" help:"Run as if started in DIR."`
	Version   kong.VersionFlag `name:"version" help:"Print the version and quit."`

	Greet      greetCmd           `cmd:"" help:"Greet someone."`
	Release    releaseCmd         `cmd:"" help:"Release the changes."`
	Render     greetCmd           `cmd:"" help:"Render again."`
	New        newCmd             `cmd:"" help:"Record a change."`
	Secret     greetCmd           `cmd:"" hidden:"" help:"A hidden command."`
	Help       kongrun.Help       `cmd:"" help:"Show the help of a command."`
	Completion kongrun.Completion `cmd:"" help:"Print a shell completion script."`
}

// result is what a run printed, and its exit status.
type result struct {
	stdout string
	stderr string
	status int
}

// run runs the test grammar as the program "demo".
func run(t *testing.T, args ...string) (result, *session, *cliapp.Runtime) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	rt := &cliapp.Runtime{Program: "demo", Stdout: &stdout, Stderr: &stderr}
	s := &session{}
	program := kongrun.Program[grammar]{
		Description: "A program to test the runner.",
		Version:     "1.2.3",
		Bindings:    []any{s},
		Parsed:      func(g *grammar) { s.directory = g.Directory },
		Explainer: cliapp.Explainer{ExitStatus: func(err error) int {
			if _, ok := errors.AsType[*releaseError](err); ok {
				return 3
			}

			if cliapp.IsUsage(err) {
				return cliapp.ExitUsage
			}

			return cliapp.ExitFailure
		}},
	}

	status := kongrun.Run(t.Context(), rt, args, program)

	return result{stdout: stdout.String(), stderr: stderr.String(), status: status}, s, rt
}

func TestRunRunsTheSelectedCommandWithTheBindings(t *testing.T) {
	t.Parallel()

	got, s, rt := run(t, "-C", "elsewhere", "greet", "Ada")

	if got != (result{}) {
		t.Errorf("result = %+v, want nothing printed and status 0", got)
	}

	if s.greeted != "Ada" || s.directory != "elsewhere" || rt.Command != "greet" {
		t.Errorf("greeted %q in %q as %q, want Ada in elsewhere as greet", s.greeted, s.directory, rt.Command)
	}

	if s.context == nil || s.context.Err() != nil {
		t.Errorf("the command got the context %v, want the context of Run", s.context)
	}
}

func TestRunReportsFailures(t *testing.T) {
	t.Parallel()

	usage := func(message string) result {
		stderr := "demo: error: " + message + "\n" +
			"  help: run \"demo --help\" for usage\n"

		return result{stderr: stderr, status: cliapp.ExitUsage}
	}

	tests := []struct {
		name string
		args []string
		want result
	}{
		{
			name: "a missing command",
			args: nil,
			want: usage("missing command"),
		},
		{
			name: "an unknown command names no component",
			args: []string{"frobnicate"},
			want: usage("unexpected argument frobnicate"),
		},
		{
			name: "a mistake after the command names the command",
			args: []string{"release", "huge"},
			want: usage(`release: <bump> must be one of "major","minor","patch" but got "huge"`),
		},
		{
			name: "an error of Validate names the command once",
			args: []string{"new", "--resume", "-k", "Added"},
			want: usage("new: --resume takes no --kind"),
		},
		{
			name: "the program picks the status and the help of its errors",
			args: []string{"release", "minor"},
			want: result{
				stderr: "demo: error: release: nothing to release\n" +
					"  help: record a change with \"demo greet\"\n",
				status: 3,
			},
		},
		{
			name: "the help of an unknown command fails",
			args: []string{"help", "frobnicate"},
			want: result{
				stderr: "demo: error: help: unexpected argument frobnicate\n",
				status: cliapp.ExitFailure,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got, _, _ := run(t, tt.args...); got != tt.want {
				t.Errorf("run %q = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}

func TestVersionPrintsTheVersionOfTheProgram(t *testing.T) {
	t.Parallel()

	got, s, _ := run(t, "--version")
	if got != (result{stdout: "1.2.3\n"}) || s.greeted != "" {
		t.Errorf("--version = %+v, want 1.2.3 alone and no command run", got)
	}
}

func TestHelpShowsTheHelpOfACommand(t *testing.T) {
	t.Parallel()

	tests := [][]string{{"help", "greet"}, {"greet", "--help"}}
	for _, args := range tests {
		got, _, _ := run(t, args...)

		isHelpOfGreet := strings.Contains(got.stdout, "demo greet") &&
			strings.Contains(got.stdout, "Whom to greet.")
		if got.status != cliapp.ExitSuccess || got.stderr != "" || !isHelpOfGreet {
			t.Errorf("%q = %+v, want the help of greet on stdout", args, got)
		}
	}

	got, _, _ := run(t, "help")
	if got.status != cliapp.ExitSuccess || !strings.Contains(got.stdout, "A program to test the runner.") {
		t.Errorf("help = %+v, want the help of the program", got)
	}
}
