package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTerminalEmbedsNerdFonts(t *testing.T) {
	cases := map[string]bool{
		"ghostty":        true,
		"rex":            true,
		"":               false,
		"tmux":           false,
		"Apple_Terminal": false,
		"WezTerm":        false,
	}

	for program, want := range cases {
		t.Setenv("TERM_PROGRAM", program)
		assert.Equal(t, want, terminalEmbedsNerdFonts(), "TERM_PROGRAM=%q", program)
	}
}
