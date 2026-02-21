package pwgen

import "testing"

func TestGenerate_Length(t *testing.T) {
	p, err := Generate(Options{Length: 24})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p) != 24 {
		t.Fatalf("expected length 24, got %d", len(p))
	}
}

func TestGenerate_NoAmbiguous(t *testing.T) {
	p, err := Generate(Options{Length: 200, NoAmbiguous: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, r := range p {
		if ambiguous[r] {
			t.Fatalf("found ambiguous char %q in password", r)
		}
	}
}
