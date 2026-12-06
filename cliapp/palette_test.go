package cliapp_test

import (
	"testing"

	"github.com/pkgshed/grundzeug/cliapp"
	"github.com/pkgshed/grundzeug/terminal"
)

func TestCommandsPaintsTheQuotedCommandsOfThePrograms(t *testing.T) {
	t.Parallel()

	paint := cliapp.NewPalette(terminal.ActivePainter(), "wlz", "git")
	literal := func(text string) string { return "\x1b[36m" + text + "\x1b[0m" }

	tests := []struct {
		name    string
		message string
		want    string
	}{
		{name: "no quotes", message: "nothing to release", want: "nothing to release"},
		{
			name:    "a command with arguments",
			message: `record one with "wlz new --empty" first`,
			want:    `record one with "` + literal("wlz new --empty") + `" first`,
		},
		{name: "a command without arguments", message: `run "git"`, want: `run "` + literal("git") + `"`},
		{
			name:    "several commands",
			message: `run "wlz batch" or "wlz release"`,
			want:    `run "` + literal("wlz batch") + `" or "` + literal("wlz release") + `"`,
		},
		{
			name:    "a quoted value that is no command",
			message: `unknown kind "Bogus", run "wlz new"`,
			want:    `unknown kind "Bogus", run "` + literal("wlz new") + `"`,
		},
		{
			name:    "a program that the palette doesn't know",
			message: `run "frz plan"`,
			want:    `run "frz plan"`,
		},
		{
			name:    "a word that only starts like a program",
			message: `the file "wlzrc" is missing`,
			want:    `the file "wlzrc" is missing`,
		},
		{
			name:    "a quote without its end",
			message: `got "wlz new`,
			want:    `got "wlz new`,
		},
		{
			name:    "a command after a quote without its partner",
			message: `the 5" disk, run "wlz new"`,
			want:    `the 5" disk, run "` + literal("wlz new") + `"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := paint.Commands(tt.message); got != tt.want {
				t.Errorf("Commands(%q) = %q, want %q", tt.message, got, tt.want)
			}
		})
	}
}

func TestThePalettePaintsEachKindOfText(t *testing.T) {
	t.Parallel()

	paint := cliapp.NewPalette(terminal.ActivePainter())

	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "success", got: paint.Success("created"), want: "\x1b[1;32mcreated\x1b[0m"},
		{name: "change", got: paint.Change("updated"), want: "\x1b[1;33mupdated\x1b[0m"},
		{name: "warning", got: paint.Warning("stopped"), want: "\x1b[1;33mstopped\x1b[0m"},
		{name: "removal", got: paint.Removal("removed"), want: "\x1b[1;31mremoved\x1b[0m"},
		{name: "muted", got: paint.Muted("kept"), want: "\x1b[2mkept\x1b[0m"},
		{name: "literal", got: paint.Literal("v1.2.3"), want: "\x1b[36mv1.2.3\x1b[0m"},
		{name: "number", got: paint.Number("3"), want: "\x1b[31m3\x1b[0m"},
		{name: "link", got: paint.Link("https://example.com"), want: "\x1b[34;4mhttps://example.com\x1b[0m"},
		{name: "error label", got: paint.ErrorLabel("error:"), want: "\x1b[1;31merror:\x1b[0m"},
		{name: "note label", got: paint.NoteLabel("note:"), want: "\x1b[1;32mnote:\x1b[0m"},
		{name: "help label", got: paint.HelpLabel("help:"), want: "\x1b[1;36mhelp:\x1b[0m"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if tt.got != tt.want {
				t.Errorf("painted %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestTheZeroPaletteLeavesTextPlain(t *testing.T) {
	t.Parallel()

	var paint cliapp.Palette

	if got := paint.Success("created") + paint.Commands(`run "wlz new"`); got != `createdrun "wlz new"` {
		t.Errorf("the zero palette painted %q", got)
	}
}
