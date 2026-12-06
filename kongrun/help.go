package kongrun

import (
	"slices"

	"github.com/alecthomas/kong"
)

// Help is a command that shows the help of a command, as "PROGRAM COMMAND
// --help" does. A grammar takes it as a command:
//
//	Help kongrun.Help `cmd:"" help:"Show the help of a command."`
type Help struct {
	Command []string `arg:"" optional:"" help:"The command to show the help of."`
}

// Run parses the command again with --help, which prints its help and ends
// the program with status 0.
func (c *Help) Run(app *kong.Kong) error {
	_, err := app.Parse(slices.Concat(c.Command, []string{"--help"}))

	return err
}
