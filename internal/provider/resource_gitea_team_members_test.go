package provider

import "testing"

func TestTeamMembersDiff(t *testing.T) {
	toAdd, toRemove := teamMembersDiff([]string{"alice", "bob"}, []string{"bob", "charlie"})

	if len(toAdd) != 1 || toAdd[0] != "charlie" {
		t.Fatalf("unexpected toAdd: %#v", toAdd)
	}
	if len(toRemove) != 1 || toRemove[0] != "alice" {
		t.Fatalf("unexpected toRemove: %#v", toRemove)
	}
}
