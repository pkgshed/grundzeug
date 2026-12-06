package prompts

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/charmbracelet/huh"
)

func TestAnAbortedOrEndedQuestionIsCancelled(t *testing.T) {
	t.Parallel()

	ended, cancel := context.WithCancel(t.Context())
	cancel()

	tests := []struct {
		name string
		ctx  context.Context //nolint:containedctx // The test case names the context of the question.
		err  error
		want error
	}{
		{name: "an answer", ctx: t.Context(), err: nil, want: nil},
		{name: "an aborted question", ctx: t.Context(), err: huh.ErrUserAborted, want: ErrCancelled},
		{name: "a question that its context ended", ctx: ended, err: huh.ErrTimeout, want: ErrCancelled},
		{name: "an answer after the context ended", ctx: ended, err: nil, want: ErrCancelled},
		{
			name: "another error stays as it is",
			ctx:  t.Context(),
			err:  io.ErrUnexpectedEOF,
			want: io.ErrUnexpectedEOF,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := answered(tt.ctx, tt.err)
			if !errors.Is(got, tt.want) || (tt.want == nil) != (got == nil) {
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
