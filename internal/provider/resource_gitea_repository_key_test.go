package provider

import "testing"

func TestRepoKeyIDParts(t *testing.T) {
	hasID, repoID, keyID, err := repoKeyIDParts("42/7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !hasID || repoID != 42 || keyID != 7 {
		t.Fatalf("unexpected parse result: %t/%d/%d", hasID, repoID, keyID)
	}

	hasID, _, _, err = repoKeyIDParts("not-an-id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hasID {
		t.Fatal("expected hasID false for invalid id")
	}
}
