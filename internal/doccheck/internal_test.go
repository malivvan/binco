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

func TestCheckAnchors(t *testing.T) {
	if problems := checkAnchors("## Hello\n[x](#hello)", "README.md"); len(problems) != 0 {
		t.Fatalf("valid anchor: %v", problems)
	}
	if problems := checkAnchors("[x](#missing)", "README.md"); len(problems) != 1 {
		t.Fatalf("missing anchor = %v", problems)
	}
}

func TestCheckNumbering(t *testing.T) {
	if problems := checkNumbering("## 1. One\n### 1.1 Sub\n## 2. Two"); len(problems) != 0 {
		t.Fatalf("valid numbering: %v", problems)
	}
	if problems := checkNumbering("## 2. Two"); len(problems) == 0 {
		t.Fatal("wrong first section number accepted")
	}
	if problems := checkNumbering("## 1. One\n### 1.2 Sub"); len(problems) == 0 {
		t.Fatal("wrong subsection number accepted")
	}
}

func TestCheckContents(t *testing.T) {
	good := "## Contents\n* [One](#1-one)\n  * [Sub](#11-sub)\n## 1. One\n### 1.1 Sub"
	if problems := checkContents(good); len(problems) != 0 {
		t.Fatalf("valid contents: %v", problems)
	}
	if problems := checkContents("## 1. One"); len(problems) == 0 {
		t.Fatal("missing Contents heading accepted")
	}
	bad := "## Contents\n* [Two](#2-two)\n## 1. One"
	if problems := checkContents(bad); len(problems) == 0 {
		t.Fatal("mismatched contents accepted")
	}
}

func TestCheckReadmeRefs(t *testing.T) {
	readme := "## 1. One"
	if problems := checkReadmeRefs("README §1", readme); len(problems) != 0 {
		t.Fatalf("valid reference: %v", problems)
	}
	if problems := checkReadmeRefs("README §9", readme); len(problems) != 1 {
		t.Fatalf("missing reference = %v", problems)
	}
}

func TestCheckSymbols(t *testing.T) {
	api := map[string]map[string]bool{"values": {"String": true}}
	if problems := checkSymbols("values.String", "README.md", api); len(problems) != 0 {
		t.Fatalf("valid symbol: %v", problems)
	}
	if problems := checkSymbols("values.Missing", "README.md", api); len(problems) != 1 {
		t.Fatalf("missing symbol = %v", problems)
	}
}
