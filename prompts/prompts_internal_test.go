package prompts

import (
	"errors"
	"io"
	"testing"

	"github.com/charmbracelet/huh"
)

func TestAnAbortedQuestionIsCancelled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "an answer", err: nil, want: nil},
		{name: "an aborted question", err: huh.ErrUserAborted, want: ErrCancelled},
		{name: "another error stays as it is", err: io.ErrUnexpectedEOF, want: io.ErrUnexpectedEOF},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := answered(tt.err); !errors.Is(got, tt.want) {
				t.Errorf("answered(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestARequiredQuestionNeedsOneChoiceAtLeast(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		required bool
		chosen   []int
		want     error
	}{
		{name: "required without a choice", required: true, chosen: nil, want: errNoChoice},
		{name: "required with a choice", required: true, chosen: []int{1}, want: nil},
		{name: "optional without a choice", required: false, chosen: nil, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := requireChoice(tt.required)(tt.chosen); !errors.Is(got, tt.want) {
				t.Errorf("validation = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOptionsKeepTheOrderOfTheLabels(t *testing.T) {
	t.Parallel()

	choices := options([]string{"Added", "Fixed"})
	if len(choices) != 2 || choices[0].Key != "Added" || choices[0].Value != 0 || choices[1].Value != 1 {
		t.Errorf("options = %+v, want Added as 0 and Fixed as 1", choices)
	}
}
