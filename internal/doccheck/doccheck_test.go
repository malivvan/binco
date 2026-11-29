package doccheck_test

import (
	"testing"

	"github.com/malivvan/binco/internal/doccheck"
)

// TestDocumentation is the doc-check the Makefile and the Docs CI job run.
func TestDocumentation(t *testing.T) {
	root, err := doccheck.FindRoot()
	if err != nil {
		t.Fatalf("FindRoot: %v", err)
	}
	problems, packages, err := doccheck.Check(root)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	for _, problem := range problems {
		t.Error(problem)
	}
	if len(problems) == 0 {
		t.Logf("doccheck: %d packages, README.md and AGENTS.md are consistent", packages)
	}
}
