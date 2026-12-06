package kongrun_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/pkgshed/grundzeug/cliapp"
)

func TestCompletionPrintsAScriptForEachShellThatNamesTheProgram(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"bash": "complete -o filenames -F _demo -- demo",
		"zsh":  "#compdef demo",
		"fish": "complete -c demo -f -a '(__demo_complete)'",
		"pwsh": "Register-ArgumentCompleter -Native -CommandName demo",
		"nu":   `export extern "demo"`,
	}

	for shell, part := range scripts {
		got, _, _ := run(t, "completion", shell)

		if got.status != cliapp.ExitSuccess || !strings.Contains(got.stdout, part) {
			t.Errorf("the %s script = %+v, want it with %q", shell, got, part)
		}

		if strings.Contains(got.stdout, "PROGRAM") {
			t.Errorf("the %s script holds the placeholder:\n%s", shell, got.stdout)
		}
	}
}

func TestCompletionSuggestsCommandsOptionsAndValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		words []string
		want  []string
	}{
		{name: "commands", words: []string{"re"}, want: []string{"release", "render"}},
		{name: "every command but the hidden one", words: []string{""}, want: []string{
			"greet", "release", "render", "new", "help", "completion",
		}},
		{name: "the values of an enum", words: []string{"release", "m"}, want: []string{"major", "minor"}},
		{name: "options", words: []string{"new", "--k"}, want: []string{"--kind"}},
		{name: "options that the command excludes", words: []string{"new", "--edit", "--r"}, want: nil},
		{
			name:  "options without exclusion",
			words: []string{"new", "--r"},
			want:  []string{"--resume", "--reason"},
		},
		{name: "an option that is given already", words: []string{"new", "-k", "Added", "--k"}, want: nil},
		{
			name:  "the options besides those given",
			words: []string{"new", "-k", "Added", "--e"},
			want:  []string{"--edit"},
		},
		{name: "directories", words: []string{"new", "-C", "sr"}, want: []string{":dirs:sr"}},
		{
			name:  "a command after a global option",
			words: []string{"-C", "x", "re"},
			want:  []string{"release", "render"},
		},
		{name: "the shells", words: []string{"completion", "f"}, want: []string{"fish"}},
		{name: "nothing after the arguments", words: []string{"release", "minor", ""}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, _, _ := run(t, append([]string{"completion", "bash", "--"}, tt.words...)...)

			var lines []string

			for line := range strings.SplitSeq(got.stdout, "\n") {
				if line != "" {
					lines = append(lines, line)
				}
			}

			if got.status != cliapp.ExitSuccess || !slices.Equal(lines, tt.want) {
				t.Errorf("completing %q = %q, status %d, want %q", tt.words, lines, got.status, tt.want)
			}
		})
	}
}
