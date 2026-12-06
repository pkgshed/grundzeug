// Package kongrun runs the command line of a program with kong. It parses
// the arguments into the grammar of the program, runs the command that
// they select, and reports its error in the layout of package cliapp. Its Help
// and Completion commands give a grammar the help of a command and the
// completion of the shells. This is the only package that imports kong and
// kong-help.
package kongrun

import (
	"context"
	"errors"
	"fmt"

	konghelp "github.com/0x5a17ed/kong-help"
	"github.com/alecthomas/kong"

	"github.com/pkgshed/grundzeug/cliapp"
)

// Program is what the runner needs to know about a program besides its
// grammar and its runtime.
type Program[G any] struct {
	// Description is the text of the help below the usage line.
	Description string
	// Version is what --version prints. The grammar takes the flag as a
	// field of the type kong.VersionFlag.
	Version string
	// Bindings are the values that kong passes to the Run methods of the
	// commands by their type, such as the runtime of the program. Run
	// methods also get the context as a context.Context, and the parser as
	// a *kong.Kong.
	Bindings []any
	// Parsed takes the global options of the grammar, such as the
	// directory of -C, after the parser read the command line and before
	// the command runs. It may be nil.
	Parsed func(grammar *G)
	// Explainer is what the program knows about its errors.
	Explainer cliapp.Explainer
}

// errMissingCommand is a command line without a command.
var errMissingCommand = errors.New("missing command")

// exitRequest unwinds the parser after kong printed the help or the
// version. kong hands over the exit status in a callback that must not
// return, and only a panic keeps it from parsing on.
type exitRequest struct {
	status int
}

// newParser builds the parser of the grammar with the streams of the
// runtime.
func newParser[G any](ctx context.Context, rt *cliapp.Runtime, grammar *G, program Program[G]) (*kong.Kong, error) {
	parser, err := kong.New(grammar,
		kong.Name(rt.Program),
		kong.Description(program.Description),
		konghelp.Help(),
		kong.Writers(rt.Stdout, rt.Stderr),
		kong.Exit(func(status int) { panic(exitRequest{status: status}) }),
		kong.Vars{"version": program.Version},
		kong.BindTo(ctx, (*context.Context)(nil)),
		kong.Bind(program.Bindings...),
	)
	if err != nil {
		return nil, fmt.Errorf("build the parser of %s: %w", rt.Program, err)
	}

	return parser, nil
}

// commandOf names the command that the parser selected, or nothing before
// it selected one.
func commandOf(ctx *kong.Context) string {
	name := ""

	for _, path := range ctx.Path {
		if path.Command != nil {
			name = path.Command.Name
		}
	}

	return name
}

// parsedCommand names the command that the parser selected before it
// failed, if any.
func parsedCommand(err error) string {
	parseError, ok := errors.AsType[*kong.ParseError](err)
	if !ok || parseError.Context == nil {
		return ""
	}

	return commandOf(parseError.Context)
}

// parseFailure is the error to report for a command line that the parser
// rejected, which is a usage error. The parser puts the name of a command
// in front of the error of its Validate method, which the component of
// the message names already, so a usage error from such a method is
// reported as the method returned it.
func parseFailure(err error) error {
	if fromValidate, ok := errors.AsType[*cliapp.UsageError](err); ok {
		return fromValidate
	}

	return &cliapp.UsageError{Err: err}
}

// Run parses the arguments into a new grammar G, runs the command that
// they select, reports its error on the stderr of the runtime, and returns
// the exit status. G is a struct of the commands and the global options.
//
// Once the parser knows the command, Run sets it as the Command of the
// runtime, which names it as the component of messages. A command line
// that the parser rejects is a usage error.
func Run[G any](ctx context.Context, rt *cliapp.Runtime, args []string, program Program[G]) (status int) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			return
		}

		request, isExit := recovered.(exitRequest)
		if !isExit {
			panic(recovered)
		}

		status = request.status
	}()

	var grammar G

	parser, err := newParser(ctx, rt, &grammar, program)
	if err != nil {
		return rt.Report(err, program.Explainer)
	}

	if len(args) == 0 {
		return rt.Report(&cliapp.UsageError{Err: errMissingCommand}, program.Explainer)
	}

	selected, err := parser.Parse(args)
	if err != nil {
		rt.Command = parsedCommand(err)

		return rt.Report(parseFailure(err), program.Explainer)
	}

	rt.Command = commandOf(selected)
	if program.Parsed != nil {
		program.Parsed(&grammar)
	}

	return rt.Report(selected.Run(), program.Explainer)
}
