// Package prompts asks questions on the terminal with charmbracelet/huh.
// This is the only package that imports huh. A cancelled question, such as
// one ended with Ctrl+C, returns ErrCancelled.
//
// The questions draw on stderr, not on stdout as huh does by default, so
// that stdout keeps what a program prints for other programs, such as one
// JSON value.
package prompts

import (
	"context"
	"errors"
	"os"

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

// answered turns huh's error for an aborted question into ErrCancelled.
func answered(err error) error {
	if errors.Is(err, huh.ErrUserAborted) {
		return ErrCancelled
	}

	return err
}

// run asks one question, as the Run method of a huh field does, but on
// stderr. A cancelled context ends the question, so a signal still stops
// the program while it waits for an answer.
func run(ctx context.Context, field huh.Field) error {
	form := huh.NewForm(huh.NewGroup(field)).WithShowHelp(false).WithInput(os.Stdin).WithOutput(os.Stderr)

	return answered(form.RunWithContext(ctx))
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
