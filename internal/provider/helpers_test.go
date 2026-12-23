package provider

import (
	"strings"
	"testing"
)

func TestResolveActionScope(t *testing.T) {
	tests := []struct {
		name      string
		scope     string
		org       string
		owner     string
		repo      string
		wantScope actionScopeConfig
		wantErr   bool
	}{
		{
			name:      "admin",
			scope:     actionScopeAdmin,
			wantScope: actionScopeConfig{Scope: actionScopeAdmin},
		},
		{
			name:      "user",
			scope:     actionScopeUser,
			wantScope: actionScopeConfig{Scope: actionScopeUser},
		},
		{
			name:      "org",
			scope:     actionScopeOrg,
			org:       "example",
			wantScope: actionScopeConfig{Scope: actionScopeOrg, Org: "example"},
		},
		{
			name:      "repo",
			scope:     actionScopeRepo,
			owner:     "alice",
			repo:      "demo",
			wantScope: actionScopeConfig{Scope: actionScopeRepo, Owner: "alice", Repo: "demo"},
		},
		{
			name:    "missing repo fields",
			scope:   actionScopeRepo,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveActionScope(tc.scope, tc.org, tc.owner, tc.repo)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.wantScope {
				t.Fatalf("unexpected scope config: %#v", got)
			}
		})
	}
}

func TestCollectPaginatedWithLimitErrorsWhenSafetyLimitReached(t *testing.T) {
	_, err := collectPaginatedWithLimit(2, func(page int) ([]int, error) {
		return []int{page}, nil
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "pagination exceeded safety limit") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCollectPaginatedWithLimitReturnsAllItemsBeforeEmptyPage(t *testing.T) {
	items, err := collectPaginatedWithLimit(3, func(page int) ([]int, error) {
		if page == 3 {
			return []int{}, nil
		}
		return []int{page}, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0] != 1 || items[1] != 2 {
		t.Fatalf("unexpected items: %#v", items)
	}
}

func TestCollectPaginatedWithLimitAllowsExactLimitWhenNextPageIsEmpty(t *testing.T) {
	items, err := collectPaginatedWithLimit(2, func(page int) ([]int, error) {
		if page == 3 {
			return []int{}, nil
		}
		return []int{page}, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0] != 1 || items[1] != 2 {
		t.Fatalf("unexpected items: %#v", items)
	}
}

func TestNormalizeSSHKey(t *testing.T) {
	key := "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAAAgQD comment\r\n"
	normalized := normalizeSSHKey(key)

	if strings.Contains(normalized, "\r") {
		t.Fatalf("expected normalized line endings, got %q", normalized)
	}
	if strings.HasSuffix(normalized, "\n") {
		t.Fatalf("expected no trailing newlines, got %q", normalized)
	}
	if normalized != "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAAAgQD comment" {
		t.Fatalf("unexpected normalized key: %q", normalized)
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
