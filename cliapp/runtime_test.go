package cliapp_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/pkgshed/grundzeug/cliapp"
)

func TestTheWorkingDirectoryIsTheNamedOneOrTheCurrentOne(t *testing.T) {
	t.Parallel()

	current, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	named := t.TempDir()

	tests := []struct {
		name         string
		directory    string
		wantWorking  string
		wantAbsolute string
	}{
		{name: "no directory", directory: "", wantWorking: ".", wantAbsolute: current},
		{name: "an absolute directory", directory: named, wantWorking: named, wantAbsolute: named},
		{
			name:         "a relative directory",
			directory:    "sub",
			wantWorking:  "sub",
			wantAbsolute: filepath.Join(current, "sub"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rt := &cliapp.Runtime{Directory: tt.directory}

			absolute, err := rt.AbsoluteDirectory()
			if err != nil {
				t.Fatal(err)
			}

			if rt.WorkingDirectory() != tt.wantWorking || absolute != tt.wantAbsolute {
				t.Errorf("working directory = %q, absolute %q, want %q and %q",
					rt.WorkingDirectory(), absolute, tt.wantWorking, tt.wantAbsolute)
			}
		})
	}
}

func TestResolveReadsAPathAsIfTheProgramStartedInTheDirectory(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	elsewhere := filepath.Join(t.TempDir(), "plan.json")

	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "a relative path", path: "plan.json", want: filepath.Join(base, "plan.json")},
		{name: "a path with a directory", path: "out/plan.json", want: filepath.Join(base, "out", "plan.json")},
		{name: "an absolute path stays", path: elsewhere, want: elsewhere},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rt := &cliapp.Runtime{Directory: base}

			got, err := rt.Resolve(tt.path)
			if err != nil || got != tt.want {
				t.Errorf("Resolve(%q) = %q, %v, want %q", tt.path, got, err, tt.want)
			}
		})
	}
}

func TestPrintLinesPrintsEachLineOnStdout(t *testing.T) {
	t.Parallel()

	rt, stdout, stderr := newRuntime()

	rt.Println("1.5.0")
	rt.PrintLines([]string{"major", "minor"})

	if want := "1.5.0\nmajor\nminor\n"; stdout.String() != want || stderr.Len() != 0 {
		t.Errorf("stdout = %q, stderr = %q, want %q on stdout alone", stdout.String(), stderr.String(), want)
	}
}

func TestNewRuntimeTakesTheStreamsAndTheClockOfTheProcess(t *testing.T) {
	t.Parallel()

	rt := cliapp.NewRuntime("wlz")

	if rt.Program != "wlz" || rt.Stdout != io.Writer(os.Stdout) || rt.Stderr != io.Writer(os.Stderr) {
		t.Errorf("runtime = %+v, want the program wlz on the streams of the process", rt)
	}

	if rt.Stdin != io.Reader(os.Stdin) || rt.Getenv == nil || rt.Now == nil || rt.Now().IsZero() {
		t.Errorf("runtime = %+v, want stdin, the environment, and the clock of the process", rt)
	}
}

func TestUsageErrorsWrapAndAreFound(t *testing.T) {
	t.Parallel()

	cause := errors.New("no draft")
	usage := cliapp.Usagef("--resume: %w", cause)

	if usage.Error() != "--resume: no draft" || !errors.Is(usage, cause) {
		t.Errorf("Usagef = %v, want the message and the cause", usage)
	}

	if !cliapp.IsUsage(usage) || !cliapp.IsUsage(&cliapp.UsageError{Err: cause}) {
		t.Error("IsUsage = false for a usage error")
	}

	if wrapped := errors.Join(cause, usage); !cliapp.IsUsage(wrapped) {
		t.Error("IsUsage = false for an error that wraps a usage error")
	}

	if cliapp.IsUsage(cause) || cliapp.IsUsage(nil) {
		t.Error("IsUsage = true for an error that is no usage error")
	}
}
