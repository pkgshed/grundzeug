package terminal

import "testing"

func TestPaintingFollowsNoColorAndDumbTerminals(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		env  map[string]string
		want bool
	}{
		{name: "no variables", env: map[string]string{}, want: true},
		{name: "a colour terminal", env: map[string]string{"TERM": "xterm-256color"}, want: true},
		{name: "an empty NO_COLOR", env: map[string]string{"NO_COLOR": ""}, want: true},
		{name: "NO_COLOR", env: map[string]string{"NO_COLOR": "1"}, want: false},
		{name: "a dumb terminal", env: map[string]string{"TERM": "dumb"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			getenv := func(name string) string { return tt.env[name] }

			if got := paintingAllowed(getenv); got != tt.want {
				t.Errorf("paintingAllowed = %v, want %v", got, tt.want)
			}
		})
	}
}
