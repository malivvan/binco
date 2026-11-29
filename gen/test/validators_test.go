package testdata

import "testing"

func TestValidators(t *testing.T) {
	if err := ValidateInt(1); err != nil {
		t.Fatalf("ValidateInt = %v", err)
	}
	if err := ValidateLength(2); err != nil {
		t.Fatalf("ValidateLength = %v", err)
	}
	if err := ValidateElem(3); err != nil {
		t.Fatalf("ValidateElem = %v", err)
	}
	if err := ValidateKey("k"); err != nil {
		t.Fatalf("ValidateKey = %v", err)
	}
}
