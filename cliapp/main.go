package cliapp

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// Main runs a program as the process: run gets a context and the
// arguments of the process after the name of the program, and Main ends
// the process with the exit status that run returns. A program calls it
// from its main function:
//
//	func main() {
//		cliapp.Main(func(ctx context.Context, args []string) int {
//			return run(ctx, args, defaultRuntime())
//		})
//	}
//
// An interrupt, such as Ctrl+C, or a termination signal cancels the
// context, so that the program can stop on its own terms, for example by
// ending a question or a command that it runs. A second signal ends the
// process at once, as if the program caught none.
func Main(run func(ctx context.Context, args []string) int) {
	os.Exit(runProcess(run, os.Args[1:]))
}

// runProcess runs the program with a context that the signals cancel. It
// stays apart from Main, so that its deferred calls run before os.Exit
// ends the process.
func runProcess(run func(ctx context.Context, args []string) int, args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Once the first signal cancelled the context, the signals get their
	// default behaviour again, which ends the process.
	context.AfterFunc(ctx, stop)

	return run(ctx, args)
}
