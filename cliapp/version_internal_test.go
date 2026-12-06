package cliapp

import "testing"

func TestTheLinkedVersionWinsOverTheRecordedOne(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		linked   string
		recorded string
		want     string
	}{
		{name: "a release build", linked: "1.2.3", recorded: "v1.2.2", want: "1.2.3"},
		{name: "a build of go install", recorded: "v1.2.3", want: "1.2.3"},
		{
			name:     "a build of a commit",
			recorded: "v0.4.1-0.20261206174044-cc559fcc5217",
			want:     "0.4.1-0.20261206174044-cc559fcc5217",
		},
		{name: "a build from a checkout", recorded: "(devel)", want: "dev"},
		{name: "a build without a version", want: "dev"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := versionOf(tt.linked, tt.recorded); got != tt.want {
				t.Errorf("versionOf(%q, %q) = %q, want %q", tt.linked, tt.recorded, got, tt.want)
			}
		})
	}
}

func TestVersionOfThisBuildIsNeverEmpty(t *testing.T) {
	t.Parallel()

	if got := Version(""); got == "" {
		t.Error("Version = an empty string, want a version or dev")
	}

	if got := Version("1.2.3"); got != "1.2.3" {
		t.Errorf("Version with a linked version = %q, want 1.2.3", got)
	}
}
