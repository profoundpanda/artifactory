package mcpserver

import (
	"strings"
	"testing"
)

func TestInstructionsSayWhetherDecksPreview(t *testing.T) {
	for _, previews := range []bool{true, false} {
		got := instructionsFor(previews)
		if strings.Contains(got, "{{") {
			t.Fatalf("previews=%v: placeholder left in instructions", previews)
		}
		if shows := strings.Contains(got, "shows .pptx files as slides"); shows != previews {
			t.Errorf("previews=%v: instructions say decks preview = %v", previews, shows)
		}
	}
}
