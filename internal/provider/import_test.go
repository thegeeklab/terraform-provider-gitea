package provider

import "testing"

func TestParseBranchProtectionImportIDPreservesSlashInRuleName(t *testing.T) {
	owner, repo, ruleName, err := parseBranchProtectionImportID("alice/project/release/1.0/feature")
	if err != nil {
		t.Fatalf("unexpected import error: %v", err)
	}

	if owner != "alice" {
		t.Fatalf("expected username alice, got %q", owner)
	}
	if repo != "project" {
		t.Fatalf("expected repo project, got %q", repo)
	}
	if ruleName != "release/1.0/feature" {
		t.Fatalf("expected slash-preserving rule name, got %q", ruleName)
	}
}

func TestParseBranchProtectionImportIDRejectsShortID(t *testing.T) {
	if _, _, _, err := parseBranchProtectionImportID("alice/project"); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseFourPartIDForIssueAttachment(t *testing.T) {
	owner, repo, issueIndex, attachmentID, err := parseFourPartID("alice:demo:12:99", "owner", "repo", "issue_index", "attachment_id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if owner != "alice" || repo != "demo" || issueIndex != "12" || attachmentID != "99" {
		t.Fatalf("unexpected parse result: %q/%q/%q/%q", owner, repo, issueIndex, attachmentID)
	}
}

func TestParseFourPartIDRejectsInvalid(t *testing.T) {
	if _, _, _, _, err := parseFourPartID("alice:demo:12", "owner", "repo", "issue_index", "attachment_id"); err == nil {
		t.Fatal("expected error")
	}
}
