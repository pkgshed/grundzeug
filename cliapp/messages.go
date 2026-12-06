package cliapp

import (
	"errors"
	"fmt"
	"strings"
)

// The exit statuses that every program shares. A program adds its own
// statuses through the ExitStatus function of its Explainer.
const (
	ExitSuccess = 0
	ExitFailure = 1
	ExitUsage   = 2
)

// Explainer is what a program knows about its own errors, which the
// layout of a message needs. Its zero value suits a program without exit
// statuses of its own and without problems behind its errors.
type Explainer struct {
	// ExitStatus picks the exit status of an error. Without it, a usage
	// error exits with ExitUsage, and any other error with ExitFailure.
	ExitStatus func(error) int
	// Problems lists the problems behind an error, one line each, such as
	// the changed files of a dirty working tree. The lines follow the
	// error, indented.
	Problems func(Palette, error) []string
	// MaxProblems caps the lines of problems below an error, so that they
	// don't flood the terminal. A line then says how many more there are.
	// Zero lists every problem.
	MaxProblems int
}

// helpingError is an error that says how to fix it.
type helpingError interface {
	error
	Help() string
}

// componentError is an error that names the part of the program that
// reports it, when that part is not the command that runs.
type componentError interface {
	error
	Component() string
}

// component names the part of the program that reports an error: the
// outermost error in the chain that names its component, or else the
// command that runs. Before the parser knows the command, there is none.
func (rt *Runtime) component(err error) string {
	if named, ok := errors.AsType[componentError](err); ok {
		return named.Component()
	}

	return rt.Command
}

// labelled formats the first line of a message on stderr: the name of the
// program, the label, and the component in front of the text. Other tools
// write to stderr too, so the name tells the messages of the program from
// theirs.
func (rt *Runtime) labelled(label, component, text string) string {
	if component == "" {
		return rt.Program + ": " + label + " " + text
	}

	return rt.Program + ": " + label + " " + component + ": " + text
}

// messageLines formats a message on stderr: its first line behind the
// name of the program, the label, and the component, and each further
// line indented below it. So every line that the program writes there
// either starts with its name or belongs to the message above it.
func (rt *Runtime) messageLines(label, component string, text []string) []string {
	lines := []string{rt.labelled(label, component, text[0])}
	for _, line := range text[1:] {
		lines = append(lines, "  "+line)
	}

	return lines
}

// Note prints a note of the command on stderr, such as why it has nothing
// to do, with the lines that belong to the note indented below it.
func (rt *Runtime) Note(message string, below ...string) {
	paint := rt.ErrorPalette()

	text := strings.Split(paint.Commands(message), "\n")
	text = append(text, below...)

	for _, line := range rt.messageLines(paint.NoteLabel("note:"), rt.Command, text) {
		_, _ = fmt.Fprintln(rt.Stderr, line)
	}
}

// Announce prints a line of the program on stderr behind a label of its
// own, such as the hook that runs next, so that the output that follows
// has an owner. The line names no component.
func (rt *Runtime) Announce(label, text string) {
	paint := rt.ErrorPalette()

	_, _ = fmt.Fprintln(rt.Stderr, rt.labelled(paint.NoteLabel(label), "", text))
}

// listed returns the lines of the problems behind an error, each indented
// below the error, and capped as the explainer says.
func listed(paint Palette, err error, explain Explainer) []string {
	if explain.Problems == nil {
		return nil
	}

	problems := explain.Problems(paint, err)
	isCapped := explain.MaxProblems > 0 && len(problems) > explain.MaxProblems

	shown := problems
	if isCapped {
		shown = problems[:explain.MaxProblems]
	}

	lines := make([]string, 0, len(shown)+1)
	for _, problem := range shown {
		lines = append(lines, "  "+problem)
	}

	if isCapped {
		lines = append(lines, fmt.Sprintf("  and %d more", len(problems)-len(shown)))
	}

	return lines
}

// help returns the help on how to fix an error, or nothing. A usage error
// points to the usage of the program.
func (rt *Runtime) help(err error) string {
	if IsUsage(err) {
		return fmt.Sprintf("run %q for usage", rt.Program+" --help")
	}

	if helping, ok := errors.AsType[helpingError](err); ok {
		return helping.Help()
	}

	return ""
}

// Describe describes an error as cargo does: the error behind the name of
// the program, an "error:" label, and its component, the problems behind
// it, and help on how to fix them behind a "help:" label.
//
// The component is the command that runs, unless an error in the chain
// names another with a Component method. The help comes from the Help
// method of an error in the chain.
func (rt *Runtime) Describe(err error, explain Explainer) []string {
	paint := rt.ErrorPalette()

	text := strings.Split(paint.Commands(err.Error()), "\n")
	lines := rt.messageLines(paint.ErrorLabel("error:"), rt.component(err), text)
	lines = append(lines, listed(paint, err, explain)...)

	help := rt.help(err)
	if help == "" {
		return lines
	}

	return append(lines, "  "+paint.HelpLabel("help:")+" "+paint.Commands(help))
}

// exitStatus is the exit status of a failed command.
func exitStatus(err error, explain Explainer) int {
	if explain.ExitStatus != nil {
		return explain.ExitStatus(err)
	}

	if IsUsage(err) {
		return ExitUsage
	}

	return ExitFailure
}

// Report prints an error on stderr, as Describe describes it, and returns
// the exit status: ExitSuccess without an error, and the status that the
// explainer picks otherwise.
func (rt *Runtime) Report(err error, explain Explainer) int {
	if err == nil {
		return ExitSuccess
	}

	for _, line := range rt.Describe(err, explain) {
		_, _ = fmt.Fprintln(rt.Stderr, line)
	}

	return exitStatus(err, explain)
}
