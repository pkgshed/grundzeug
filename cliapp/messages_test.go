package cliapp_test

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/pkgshed/grundzeug/cliapp"
	"github.com/pkgshed/grundzeug/terminal"
)

// newRuntime builds a runtime of the program "wlz" that paints nothing and
// keeps what the program prints.
func newRuntime() (rt *cliapp.Runtime, stdout, stderr *bytes.Buffer) {
	stdout, stderr = &bytes.Buffer{}, &bytes.Buffer{}

	rt = &cliapp.Runtime{
		Program:         "wlz",
		PaintedPrograms: []string{"git"},
		Stdout:          stdout,
		Stderr:          stderr,
	}

	return rt, stdout, stderr
}

// helpfulError is an error that says how to fix it.
type helpfulError struct {
	message string
	help    string
}

func (e *helpfulError) Error() string { return e.message }
func (e *helpfulError) Help() string  { return e.help }

// tagHelperError is an error of a part of the program that names itself.
type tagHelperError struct {
	message string
}

func (e *tagHelperError) Error() string     { return e.message }
func (e *tagHelperError) Component() string { return "tag helper" }

var (
	errNothing = errors.New("no unreleased changes")
	errGit     = errors.New("git commit: error: pathspec 'a'\nerror: pathspec 'b'")
)

func TestDescribeLaysOutAnError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		command string
		err     error
		want    []string
	}{
		{
			name:    "the command that runs is the component",
			command: "batch",
			err:     errNothing,
			want:    []string{"wlz: error: batch: no unreleased changes"},
		},
		{
			name: "before the parser knows the command, there is no component",
			err:  errNothing,
			want: []string{"wlz: error: no unreleased changes"},
		},
		{
			name:    "an error that names its component replaces the command",
			command: "release",
			err:     &tagHelperError{message: `check: "sh" exited with status 1`},
			want:    []string{`wlz: error: tag helper: check: "sh" exited with status 1`},
		},
		{
			name:    "a wrapped error still names its component",
			command: "release",
			err:     fmt.Errorf("tag the commit: %w", &tagHelperError{message: "create failed"}),
			want:    []string{"wlz: error: tag helper: tag the commit: create failed"},
		},
		{
			name:    "further lines of the message are indented below it",
			command: "release",
			err:     errGit,
			want: []string{
				"wlz: error: release: git commit: error: pathspec 'a'",
				"  error: pathspec 'b'",
			},
		},
		{
			name:    "the help of an error follows it",
			command: "next",
			err:     &helpfulError{message: "the bump patch is below minor", help: "pass --force"},
			want:    []string{"wlz: error: next: the bump patch is below minor", "  help: pass --force"},
		},
		{
			name:    "a usage error points to the usage of the program",
			command: "next",
			err:     cliapp.Usagef("--date: expected a date, but got %q", "soon"),
			want: []string{
				`wlz: error: next: --date: expected a date, but got "soon"`,
				`  help: run "wlz --help" for usage`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rt, _, _ := newRuntime()
			rt.Command = tt.command

			if got := rt.Describe(tt.err, cliapp.Explainer{}); !slices.Equal(got, tt.want) {
				t.Errorf("Describe = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDescribeListsTheProblemsBehindAnError(t *testing.T) {
	t.Parallel()

	problems := func(_ cliapp.Palette, _ error) []string {
		return []string{"VERSION: modified", "notes.txt: untracked", "go.mod: modified"}
	}
	dirty := &helpfulError{message: "the working tree has changes", help: "commit them first"}

	tests := []struct {
		name string
		max  int
		want []string
	}{
		{
			name: "every problem without a cap",
			max:  0,
			want: []string{
				"wlz: error: release: the working tree has changes",
				"  VERSION: modified",
				"  notes.txt: untracked",
				"  go.mod: modified",
				"  help: commit them first",
			},
		},
		{
			name: "a cap counts the problems that it leaves out",
			max:  2,
			want: []string{
				"wlz: error: release: the working tree has changes",
				"  VERSION: modified",
				"  notes.txt: untracked",
				"  and 1 more",
				"  help: commit them first",
			},
		},
		{
			name: "a cap that fits every problem leaves none out",
			max:  3,
			want: []string{
				"wlz: error: release: the working tree has changes",
				"  VERSION: modified",
				"  notes.txt: untracked",
				"  go.mod: modified",
				"  help: commit them first",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rt, _, _ := newRuntime()
			rt.Command = "release"

			got := rt.Describe(dirty, cliapp.Explainer{Problems: problems, MaxProblems: tt.max})
			if !slices.Equal(got, tt.want) {
				t.Errorf("Describe = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDescribePaintsTheLabelsAndTheQuotedCommands(t *testing.T) {
	t.Parallel()

	rt, _, _ := newRuntime()
	rt.Command = "check"
	rt.StderrPainter = terminal.ActivePainter()

	err := &helpfulError{message: "no change file", help: `record one with "wlz new"`}

	got := rt.Describe(err, cliapp.Explainer{})
	want := []string{
		"wlz: \x1b[1;31merror:\x1b[0m check: no change file",
		"  \x1b[1;36mhelp:\x1b[0m record one with \"\x1b[36mwlz new\x1b[0m\"",
	}

	if !slices.Equal(got, want) {
		t.Errorf("Describe = %q, want %q", got, want)
	}
}

func TestReportPrintsTheErrorAndPicksTheExitStatus(t *testing.T) {
	t.Parallel()

	statusThree := func(error) int { return 3 }

	tests := []struct {
		name       string
		err        error
		explain    cliapp.Explainer
		wantStatus int
		wantStderr string
	}{
		{name: "no error", err: nil, wantStatus: cliapp.ExitSuccess, wantStderr: ""},
		{
			name:       "an error fails",
			err:        errNothing,
			wantStatus: cliapp.ExitFailure,
			wantStderr: "wlz: error: batch: no unreleased changes\n",
		},
		{
			name:       "a usage error has its own status",
			err:        cliapp.Usagef("missing command"),
			wantStatus: cliapp.ExitUsage,
			wantStderr: "wlz: error: batch: missing command\n  help: run \"wlz --help\" for usage\n",
		},
		{
			name:       "the program picks the status of its own errors",
			err:        errNothing,
			explain:    cliapp.Explainer{ExitStatus: statusThree},
			wantStatus: 3,
			wantStderr: "wlz: error: batch: no unreleased changes\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rt, stdout, stderr := newRuntime()
			rt.Command = "batch"

			status := rt.Report(tt.err, tt.explain)
			if status != tt.wantStatus || stderr.String() != tt.wantStderr || stdout.Len() != 0 {
				t.Errorf("Report = %d, stderr %q, stdout %q, want %d and %q on stderr alone",
					status, stderr.String(), stdout.String(), tt.wantStatus, tt.wantStderr)
			}
		})
	}
}

func TestNotePrintsANoteOfTheCommandWithItsLinesBelowIt(t *testing.T) {
	t.Parallel()

	rt, stdout, stderr := newRuntime()
	rt.Command = "new"

	rt.Note("the draft has problems", `unknown kind "Nope"`, `missing required field "pr"`)
	rt.Command = ""
	rt.Note("nothing to do")

	want := "wlz: note: new: the draft has problems\n" +
		"  unknown kind \"Nope\"\n" +
		"  missing required field \"pr\"\n" +
		"wlz: note: nothing to do\n"
	if stderr.String() != want || stdout.Len() != 0 {
		t.Errorf("stderr = %q, stdout = %q, want %q on stderr alone", stderr.String(), stdout.String(), want)
	}
}

func TestAnnouncePrintsALineBehindItsOwnLabelWithoutAComponent(t *testing.T) {
	t.Parallel()

	rt, _, stderr := newRuntime()
	rt.Command = "release"

	rt.Announce("hook afterWrite:", "cp VERSION version.txt")

	if want := "wlz: hook afterWrite: cp VERSION version.txt\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}
