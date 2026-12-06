package terminal_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pkgshed/grundzeug/terminal"
)

func TestIsTerminalRejectsFilesThatAreNoTerminal(t *testing.T) {
	t.Parallel()

	regular, err := os.Create(filepath.Join(t.TempDir(), "file"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = regular.Close() })

	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = devNull.Close() })

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = reader.Close()
		_ = writer.Close()
	})

	tests := []struct {
		name string
		file *os.File
	}{
		{name: "a regular file", file: regular},
		{name: "the null device, a character device", file: devNull},
		{name: "a pipe", file: reader},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if terminal.IsTerminal(tt.file) {
				t.Errorf("IsTerminal = true for %s, want false", tt.name)
			}
		})
	}
}

func TestPaintGivesTextItsAttributesWhenActive(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		painter    terminal.Painter
		text       string
		attributes []terminal.Attribute
		want       string
	}{
		{
			name:       "one attribute",
			painter:    terminal.ActivePainter(),
			text:       "kept",
			attributes: []terminal.Attribute{terminal.Faint},
			want:       "\x1b[2mkept\x1b[0m",
		},
		{
			name:       "several attributes",
			painter:    terminal.ActivePainter(),
			text:       "created",
			attributes: []terminal.Attribute{terminal.Bold, terminal.Green},
			want:       "\x1b[1;32mcreated\x1b[0m",
		},
		{name: "no attributes", painter: terminal.ActivePainter(), text: "plain", want: "plain"},
		{
			name:       "empty text",
			painter:    terminal.ActivePainter(),
			text:       "",
			attributes: []terminal.Attribute{terminal.Cyan},
			want:       "",
		},
		{
			name:       "the zero painter",
			painter:    terminal.Painter{},
			text:       "created",
			attributes: []terminal.Attribute{terminal.Bold, terminal.Green},
			want:       "created",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.painter.Paint(tt.text, tt.attributes...); got != tt.want {
				t.Errorf("Paint = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPainterForAFileThatIsNoTerminalPaintsNothing(t *testing.T) {
	t.Parallel()

	file, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = file.Close() })

	allowAll := func(string) string { return "" }

	got := terminal.PainterFor(file, allowAll)
	if got.Active() || got.Paint("text", terminal.Bold) != "text" {
		t.Errorf("PainterFor a file = %+v, want a painter that paints nothing", got)
	}
}
