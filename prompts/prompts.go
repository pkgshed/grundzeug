// Package prompts asks questions on the terminal with charmbracelet/huh.
// This is the only package that imports huh and bubbletea, which huh runs
// on. A cancelled question, such as one ended with Ctrl+C or a signal,
// returns ErrCancelled.
//
// The questions draw on stderr, not on stdout as huh does by default, so
// that stdout keeps what a program prints for other programs, such as one
// JSON value.
package prompts

import (
	"context"
	"errors"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"

	"github.com/pkgshed/grundzeug/terminal"
)

// ErrCancelled reports a question that the user cancelled. A program
// wraps it to say what the cancelled question leaves undone.
var ErrCancelled = errors.New("cancelled")

// Terminal asks questions on the terminal of the process: it reads the
// answers from stdin and draws the questions on stderr.
type Terminal struct{}

// Interactive reports whether there is a terminal to ask questions on:
// stdin for the answers, and stderr for the questions.
func (Terminal) Interactive() bool {
	return terminal.IsTerminal(os.Stdin) && terminal.IsTerminal(os.Stderr)
}

// answered turns the end of a question that the user aborted, or that its
// context ended, into ErrCancelled. When the context ends, huh returns
// either a timeout or, at times, no error with the preselected answer, so
// an ended context cancels the question whatever huh returned. A signal
// is what usually ends the context, and the program must not go on with
// an answer that nobody gave.
func answered(ctx context.Context, err error) error {
	isAborted := errors.Is(err, huh.ErrUserAborted)
	isEnded := ctx.Err() != nil

	if isAborted || isEnded {
		return ErrCancelled
	}

	return err
}

// run asks one question, as the Run method of a huh field does, but on
// stderr. A cancelled context ends the question, so a signal still stops
// the program while it waits for an answer.
//
// The question leaves the signals to the context, which cliapp.Main
// cancels on a signal. bubbletea would otherwise catch them as well: it
// ends the question on a termination signal as if it had an answer, and
// it hangs when the context ends first.
func run(ctx context.Context, field huh.Field) error {
	form := huh.NewForm(huh.NewGroup(field)).
		WithShowHelp(false).
		WithProgramOptions(tea.WithReportFocus(), tea.WithoutSignalHandler()).
		WithInput(os.Stdin).
		WithOutput(os.Stderr)

	return answered(ctx, form.RunWithContext(ctx))
}

// Text asks for one line of text, which validate accepts.
func (Terminal) Text(ctx context.Context, message, placeholder string, validate func(string) error) (string, error) {
	var answer string

	input := huh.NewInput().Title(message).Placeholder(placeholder).Validate(validate).Value(&answer)

	return answer, run(ctx, input)
}

// Lines asks for several lines of text, which validate accepts.
func (Terminal) Lines(ctx context.Context, message string, validate func(string) error) (string, error) {
	var answer string

	text := huh.NewText().Title(message).Validate(validate).Value(&answer)

	return answer, run(ctx, text)
}

func options(labels []string) []huh.Option[int] {
	choices := make([]huh.Option[int], len(labels))
	for index, label := range labels {
		choices[index] = huh.NewOption(label, index)
	}

	return choices
}

// Choice asks for one of the labels and returns its index.
func (Terminal) Choice(ctx context.Context, message string, labels []string) (int, error) {
	var index int

	selection := huh.NewSelect[int]().Title(message).Options(options(labels)...).Value(&index)

	return index, run(ctx, selection)
}

// errNoChoice keeps a required question open until one choice is made.
var errNoChoice = errors.New("choose one at least")

// requireChoice returns the validation of a question for any number of
// choices: a required question needs one at least.
func requireChoice(required bool) func([]int) error {
	return func(chosen []int) error {
		if required && len(chosen) == 0 {
			return errNoChoice
		}

		return nil
	}
}

// Choices asks for any number of the labels and returns their indices. A
// required question needs one at least.
func (Terminal) Choices(ctx context.Context, message string, labels []string, required bool) ([]int, error) {
	var indices []int

	selection := huh.NewMultiSelect[int]().Title(message).Options(options(labels)...).
		Validate(requireChoice(required)).Value(&indices)

	return indices, run(ctx, selection)
}

// YesNo asks a yes or no question with the given answer preselected.
func (Terminal) YesNo(ctx context.Context, message string, initial bool) (bool, error) {
	answer := initial

	confirm := huh.NewConfirm().Title(message).Affirmative("Yes").Negative("No").Value(&answer)

	return answer, run(ctx, confirm)
}
