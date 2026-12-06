package cliapp

import (
	"slices"
	"strings"

	"github.com/pkgshed/grundzeug/terminal"
)

// Palette paints the output of a program for a stream. Its colours follow
// the help, which kong-help paints: what one types, such as a path or a
// commit, is cyan. A verb tells at a glance what happened: green for
// something new or done, yellow for a change or a warning, red for a
// removal, and faint where nothing changed. Numbers, versions among them,
// are red, and web addresses are blue and underlined, as links look.
// Without a terminal, the palette leaves the text plain, and so does its
// zero value.
type Palette struct {
	painter terminal.Painter
	// programs are the programs whose quoted commands Commands paints.
	programs []string
}

// NewPalette returns a palette that paints with the painter, and that
// paints the quoted commands of the programs in messages.
func NewPalette(painter terminal.Painter, programs ...string) Palette {
	return Palette{painter: painter, programs: programs}
}

// Success paints a verb for something new or done, such as created.
func (p Palette) Success(verb string) string {
	return p.painter.Paint(verb, terminal.Bold, terminal.Green)
}

// Change paints a verb for a change to something that exists, such as
// updated.
func (p Palette) Change(verb string) string {
	return p.painter.Paint(verb, terminal.Bold, terminal.Yellow)
}

// Warning paints a verb that wants attention, such as stopped.
func (p Palette) Warning(verb string) string {
	return p.painter.Paint(verb, terminal.Bold, terminal.Yellow)
}

// Removal paints a verb for something removed.
func (p Palette) Removal(verb string) string {
	return p.painter.Paint(verb, terminal.Bold, terminal.Red)
}

// Muted paints what recedes, such as a verb where nothing changed.
func (p Palette) Muted(text string) string {
	return p.painter.Paint(text, terminal.Faint)
}

// Literal paints what one could type, such as a tag, a commit, or a path.
func (p Palette) Literal(text string) string {
	return p.painter.Paint(text, terminal.Cyan)
}

// Number paints a number or a version.
func (p Palette) Number(text string) string {
	return p.painter.Paint(text, terminal.Red)
}

// Link paints a web address.
func (p Palette) Link(url string) string {
	return p.painter.Paint(url, terminal.Blue, terminal.Underline)
}

// ErrorLabel paints the label of an error, such as "error:".
func (p Palette) ErrorLabel(label string) string {
	return p.painter.Paint(label, terminal.Bold, terminal.Red)
}

// NoteLabel paints the label of a note, such as "note:".
func (p Palette) NoteLabel(label string) string {
	return p.painter.Paint(label, terminal.Bold, terminal.Green)
}

// HelpLabel paints the label of the help below an error, such as "help:".
func (p Palette) HelpLabel(label string) string {
	return p.painter.Paint(label, terminal.Bold, terminal.Cyan)
}

// Commands paints each command of the programs of the palette that a
// message holds in double quotes, such as "wlz new --empty", like a
// literal. The quotes stay plain.
func (p Palette) Commands(message string) string {
	var painted strings.Builder

	rest := message
	for {
		quote := strings.IndexByte(rest, '"')
		if quote < 0 {
			break
		}

		painted.WriteString(rest[:quote+1])
		rest = rest[quote+1:]

		command, found := p.quotedCommand(rest)
		if !found {
			continue
		}

		painted.WriteString(p.Literal(command) + `"`)
		rest = rest[len(command)+1:]
	}

	painted.WriteString(rest)

	return painted.String()
}

// quotedCommand returns the command of one of the programs at the start
// of the text, which follows an opening quote, up to the closing quote.
func (p Palette) quotedCommand(text string) (string, bool) {
	command, _, closed := strings.Cut(text, `"`)
	if !closed {
		return "", false
	}

	program, _, _ := strings.Cut(command, " ")

	return command, slices.Contains(p.programs, program)
}
