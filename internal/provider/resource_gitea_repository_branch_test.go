package provider

import "testing"

func TestRepoBranchIDPartsPreservesSlashInBranchName(t *testing.T) {
	hasID, repoID, branchID, err := repoBranchIDParts("123/feature/foo/bar")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !hasID {
		t.Fatal("expected ID to parse")
	}
	if repoID != 123 {
		t.Fatalf("expected repo ID 123, got %d", repoID)
	}
	if branchID != "feature/foo/bar" {
		t.Fatalf("expected branch name to be preserved, got %q", branchID)
	}
}

func TestRepoBranchIDPartsRejectsMissingBranch(t *testing.T) {
	hasID, _, _, err := repoBranchIDParts("123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hasID {
		t.Fatal("expected hasID false")
	}
}
