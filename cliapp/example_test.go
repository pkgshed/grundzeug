package cliapp_test

import (
	"errors"
	"os"
	"strconv"

	"github.com/pkgshed/grundzeug/cliapp"
)

// staleError is an error of a program that says how to fix it.
type staleError struct{}

func (*staleError) Error() string { return "the change data changed since the plan" }
func (*staleError) Help() string  { return `plan again with "wlz next --json"` }

// A program reports the error of a command with Report, and exits with the
// status that it returns. The example writes to stdout to show the message.
func ExampleRuntime_Report() {
	rt := cliapp.NewRuntime("wlz")
	rt.Stderr = os.Stdout
	rt.Command = "batch"

	explain := cliapp.Explainer{
		ExitStatus: func(err error) int {
			if _, ok := errors.AsType[*staleError](err); ok {
				return 4
			}

			return cliapp.ExitFailure
		},
	}

	status := rt.Report(&staleError{}, explain)
	rt.Println("exit status " + strconv.Itoa(status))

	// Output:
	// wlz: error: batch: the change data changed since the plan
	//   help: plan again with "wlz next --json"
	// exit status 4
}
