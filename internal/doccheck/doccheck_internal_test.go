package doccheck

import "testing"

func TestCheckRetiredMatchesWholeWords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		text string
		want int
	}{
		{"the package is called value", 0},
		{"the scanner decomposes type names", 0},
		{"the compose package was renamed", 1},
		{"import github.com/malivvan/binco/compose", 1},
	}
	for _, tt := range tests {
		if got := len(checkRetired(tt.text, "test")); got != tt.want {
			t.Errorf("checkRetired(%q) = %d problem(s); want %d", tt.text, got, tt.want)
		}
	}
}
