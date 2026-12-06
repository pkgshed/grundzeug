package cliapp_test

import (
	"testing"

	"github.com/pkgshed/grundzeug/terminal"
)

// release is a value with a field without a value, as programs print it.
type release struct {
	Version string  `json:"version"`
	Tag     *string `json:"tag"`
	Link    string  `json:"link"`
}

func TestPrintJSONSuitsWhatReadsIt(t *testing.T) {
	t.Parallel()

	value := release{Version: "1.5.0", Link: "https://example.com/a?b=1&c=<2>"}
	key := func(name string) string { return "\x1b[36m\"" + name + "\"\x1b[0m:" }

	tests := []struct {
		name     string
		terminal bool
		painter  terminal.Painter
		want     string
	}{
		{
			name: "compact and plain without a terminal, with HTML characters as they are",
			want: `{"version":"1.5.0","tag":null,"link":"https://example.com/a?b=1&c=<2>"}` + "\n",
		},
		{
			name:     "indented on a terminal",
			terminal: true,
			want: "{\n" +
				"  \"version\": \"1.5.0\",\n" +
				"  \"tag\": null,\n" +
				"  \"link\": \"https://example.com/a?b=1&c=<2>\"\n" +
				"}\n",
		},
		{
			name:     "indented and coloured on a terminal that paints",
			terminal: true,
			painter:  terminal.ActivePainter(),
			want: "{\n" +
				"  " + key("version") + " \"1.5.0\",\n" +
				"  " + key("tag") + " \x1b[2mnull\x1b[0m,\n" +
				"  " + key("link") + " \"https://example.com/a?b=1&c=<2>\"\n" +
				"}\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rt, stdout, stderr := newRuntime()
			rt.StdoutIsTerminal = tt.terminal
			rt.Painter = tt.painter

			if err := rt.PrintJSON(value); err != nil {
				t.Fatal(err)
			}

			if stdout.String() != tt.want || stderr.Len() != 0 {
				t.Errorf("stdout = %q, stderr = %q, want %q on stdout alone",
					stdout.String(), stderr.String(), tt.want)
			}
		})
	}
}

func TestWriteJSONPassesEncodedJSONOn(t *testing.T) {
	t.Parallel()

	rt, stdout, _ := newRuntime()

	if err := rt.WriteJSON([]byte(`{"inputs":["date","force"]}` + "\n")); err != nil {
		t.Fatal(err)
	}

	if want := `{"inputs":["date","force"]}` + "\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestPrintJSONFailsForAValueThatJSONCannotHold(t *testing.T) {
	t.Parallel()

	rt, stdout, _ := newRuntime()

	if err := rt.PrintJSON(func() {}); err == nil || stdout.Len() != 0 {
		t.Errorf("PrintJSON = %v with %q on stdout, want an error and nothing printed", err, stdout.String())
	}
}
