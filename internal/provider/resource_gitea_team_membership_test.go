package provider

import "testing"

func TestParseTeamMembershipID(t *testing.T) {
	teamID, username, err := parseTeamMembershipID("123/alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if teamID != 123 || username != "alice" {
		t.Fatalf("unexpected parse result: %d/%q", teamID, username)
	}

	teamID, username, err = parseTeamMembershipID("123_alice")
	if err != nil {
		t.Fatalf("unexpected error for legacy format: %v", err)
	}
	if teamID != 123 || username != "alice" {
		t.Fatalf("unexpected legacy parse result: %d/%q", teamID, username)
	}
}
