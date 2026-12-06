//go:build unix

package cliapp

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"syscall"
	"testing"
	"time"
)

// childMode makes the test binary act as a program that calls Main, so a
// test can watch how the process ends.
const childMode = "GRUNDZEUG_TEST_MAIN"

// patience is how long a test waits for a signal or a child process.
const patience = 10 * time.Second

func TestMain(m *testing.M) {
	switch os.Getenv(childMode) {
	case "exit":
		Main(func(_ context.Context, args []string) int { return 3 + len(args) })
	case "second-signal":
		Main(signalTwice)
	}

	os.Exit(m.Run())
}

// signalTwice interrupts its own process, waits for the context to end,
// and interrupts it again, which ends the process. The default behaviour
// returns right after the context ends, in a goroutine of its own, so the
// later interrupts repeat until one ends the process, as a person would
// press Ctrl+C again.
func signalTwice(ctx context.Context, _ []string) int {
	_ = syscall.Kill(os.Getpid(), syscall.SIGINT)

	select {
	case <-ctx.Done():
	case <-time.After(patience):
		return 1
	}

	for deadline := time.Now().Add(patience); time.Now().Before(deadline); {
		_ = syscall.Kill(os.Getpid(), syscall.SIGINT)
		time.Sleep(10 * time.Millisecond)
	}

	return 2
}

// runChild runs the test binary as a program in the mode, with the
// arguments.
func runChild(t *testing.T, mode string, args ...string) *os.ProcessState {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 2*patience)
	defer cancel()

	child := exec.CommandContext(ctx, os.Args[0], args...)
	child.Env = append(os.Environ(), childMode+"="+mode)

	err := child.Run()
	if _, isExit := errors.AsType[*exec.ExitError](err); err != nil && !isExit {
		t.Fatalf("run the child: %v", err)
	}

	return child.ProcessState
}

func TestRunProcessPassesTheArgumentsAndReturnsTheStatus(t *testing.T) {
	t.Parallel()

	var got []string

	status := runProcess(func(ctx context.Context, args []string) int {
		got = args

		if ctx.Err() != nil {
			return 1
		}

		return 4
	}, []string{"next", "--json"})

	if status != 4 || !slices.Equal(got, []string{"next", "--json"}) {
		t.Errorf("runProcess = %d with %q, want 4 with the arguments", status, got)
	}
}

func TestAnInterruptCancelsTheContext(t *testing.T) {
	status := runProcess(func(ctx context.Context, _ []string) int {
		if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
			t.Errorf("interrupt the test: %v", err)

			return 1
		}

		select {
		case <-ctx.Done():
			return 0
		case <-time.After(patience):
			return 2
		}
	}, nil)

	if status != 0 {
		t.Errorf("runProcess = %d, want 0 after the interrupt cancelled the context", status)
	}
}

func TestMainEndsTheProcessWithTheStatusOfRun(t *testing.T) {
	t.Parallel()

	state := runChild(t, "exit", "batch", "--json")
	if state.ExitCode() != 5 {
		t.Errorf("exit status = %d, want 5 from two arguments", state.ExitCode())
	}
}

func TestASecondInterruptEndsTheProcess(t *testing.T) {
	t.Parallel()

	state := runChild(t, "second-signal")

	status, ok := state.Sys().(syscall.WaitStatus)
	if !ok || !status.Signaled() || status.Signal() != syscall.SIGINT {
		t.Errorf("the child ended with %v, want the end of an interrupt", state)
	}
}
