package gen

import (
	"testing"

	"github.com/malivvan/binco/gen/testdata"
)

func TestFixtureValidators(t *testing.T) {
	if err := testdata.ValidateInt(1); err != nil {
		t.Fatalf("ValidateInt = %v", err)
	}
	if err := testdata.ValidateLength(2); err != nil {
		t.Fatalf("ValidateLength = %v", err)
	}
	if err := testdata.ValidateElem(3); err != nil {
		t.Fatalf("ValidateElem = %v", err)
	}
	if err := testdata.ValidateKey("k"); err != nil {
		t.Fatalf("ValidateKey = %v", err)
	}
}
