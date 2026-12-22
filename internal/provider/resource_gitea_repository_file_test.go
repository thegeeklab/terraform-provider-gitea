package provider

import (
	"context"
	"encoding/base64"
	"net/url"
	"testing"
	"time"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRepositoryFileIDRoundTrip(t *testing.T) {
	owner := "alice"
	repo := "project"
	branch := "feature/foo bar"
	filePath := "docs/read me.txt"

	id := buildRepositoryFileID(owner, repo, branch, filePath)
	wantID := owner + "/" + repo + "/" + url.QueryEscape(branch) + "/" + url.QueryEscape(filePath)
	if id != wantID {
		t.Fatalf("expected canonical id %q, got %q", wantID, id)
	}

	gotOwner, gotRepo, gotBranch, gotFilePath, err := parseRepositoryFileID(id)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if gotOwner != owner || gotRepo != repo || gotBranch != branch || gotFilePath != filePath {
		t.Fatalf("round trip mismatch: got %q/%q/%q/%q", gotOwner, gotRepo, gotBranch, gotFilePath)
	}
}

func TestRepositoryFileParseLegacyIDBestEffort(t *testing.T) {
	owner, repo, branch, filePath, err := parseRepositoryFileID("alice/project/main/docs/readme.md")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if owner != "alice" || repo != "project" || branch != "main" || filePath != "docs/readme.md" {
		t.Fatalf("unexpected legacy parse result: %q/%q/%q/%q", owner, repo, branch, filePath)
	}
}

func TestSetRepositoryFileResourceDataUsesCanonicalID(t *testing.T) {
	data := GiteaRepositoryFileResourceModel{
		Username: types.StringValue("alice"),
		Name:     types.StringValue("project"),
		Branch:   types.StringValue("feature/foo"),
	}

	content := base64.StdEncoding.EncodeToString([]byte("hello"))
	response := &gitea.FileResponse{
		Content: &gitea.ContentsResponse{
			Path:    "docs/read me.txt",
			SHA:     "blob-sha",
			Size:    5,
			Content: &content,
		},
		Commit: &gitea.FileCommitResponse{
			CommitMeta: gitea.CommitMeta{
				SHA:     "commit-sha",
				Created: time.Unix(10, 0),
			},
		},
	}

	setRepositoryFileResourceData(context.Background(), response, &data)

	wantID := buildRepositoryFileID("alice", "project", "feature/foo", "docs/read me.txt")
	if data.ID.ValueString() != wantID {
		t.Fatalf("expected canonical id %q, got %q", wantID, data.ID.ValueString())
	}
	if data.FilePath.ValueString() != "docs/read me.txt" {
		t.Fatalf("expected file_path to be authoritative, got %q", data.FilePath.ValueString())
	}
	if data.LastCommitSHA.ValueString() != "commit-sha" {
		t.Fatalf("expected last_commit_sha commit-sha, got %q", data.LastCommitSHA.ValueString())
	}
	if data.Size.ValueInt64() != 5 {
		t.Fatalf("expected size 5, got %d", data.Size.ValueInt64())
	}
}

func TestSetRepositoryFileResourceDataAllowsNilCommit(t *testing.T) {
	data := GiteaRepositoryFileResourceModel{
		Username: types.StringValue("alice"),
		Name:     types.StringValue("project"),
		Branch:   types.StringValue("main"),
	}

	content := "aGVsbG8="
	setRepositoryFileResourceData(context.Background(), &gitea.FileResponse{
		Content: &gitea.ContentsResponse{
			Path:    "README.md",
			SHA:     "blob-sha",
			Size:    5,
			Content: &content,
		},
	}, &data)

	if data.LastCommitSHA.ValueString() != "" {
		t.Fatalf("expected empty last_commit_sha, got %q", data.LastCommitSHA.ValueString())
	}
}

func TestParseRFC3339Maybe(t *testing.T) {
	if _, ok := parseRFC3339Maybe(""); ok {
		t.Fatal("expected empty string to fail")
	}
	if _, ok := parseRFC3339Maybe("not-a-date"); ok {
		t.Fatal("expected invalid date to fail")
	}
	if ts, ok := parseRFC3339Maybe("2024-01-02T03:04:05Z"); !ok {
		t.Fatal("expected valid RFC3339 date to parse")
	} else if ts.Year() != 2024 {
		t.Fatalf("unexpected parsed year: %d", ts.Year())
	}
}
