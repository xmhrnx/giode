package base

import "testing"

func TestResetSemanticIDsReleasesTargets(t *testing.T) {
	t.Cleanup(ResetSemanticIDs)
	target := new(int)
	first := semanticID(SemanticButton, target)
	if semanticID(SemanticButton, target) != first {
		t.Fatal("target ID changed between frames")
	}
	ResetSemanticIDs()
	if len(semanticIDs) != 0 {
		t.Fatal("old targets still retained")
	}
	if semanticID(SemanticButton, target) == first {
		t.Fatal("stale target ID reused")
	}
}
