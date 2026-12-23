package provider

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestMigrateLegacyMigrationCloneAddresseValue(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		legacy   types.String
		current  types.String
		expected types.String
	}{
		"no legacy value keeps current": {
			legacy:   types.StringNull(),
			current:  types.StringValue("https://example.com/repo.git"),
			expected: types.StringValue("https://example.com/repo.git"),
		},
		"empty legacy value keeps current": {
			legacy:   types.StringValue(""),
			current:  types.StringValue("https://example.com/repo.git"),
			expected: types.StringValue("https://example.com/repo.git"),
		},
		"legacy value fills null current": {
			legacy:   types.StringValue("https://example.com/repo.git"),
			current:  types.StringNull(),
			expected: types.StringValue("https://example.com/repo.git"),
		},
		"legacy value fills empty current": {
			legacy:   types.StringValue("https://example.com/repo.git"),
			current:  types.StringValue(""),
			expected: types.StringValue("https://example.com/repo.git"),
		},
		"current value wins over legacy": {
			legacy:   types.StringValue("https://legacy.example.com/repo.git"),
			current:  types.StringValue("https://example.com/repo.git"),
			expected: types.StringValue("https://example.com/repo.git"),
		},
		"both null stays null": {
			legacy:   types.StringNull(),
			current:  types.StringNull(),
			expected: types.StringNull(),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual := migrateLegacyMigrationCloneAddresseValue(tc.legacy, tc.current)
			if !actual.Equal(tc.expected) {
				t.Fatalf("expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func TestRepositoryResourceUpgradeStateMigratesLegacyCloneAddresse(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	upgraders := (&GiteaRepositoryResource{}).UpgradeState(ctx)

	testCases := map[string]struct {
		version         int64
		rawState        map[string]interface{}
		expectedAddress string
	}{
		"version 1 copies legacy typo into empty address": {
			version: 1,
			rawState: map[string]interface{}{
				"migration_clone_addresse": "https://example.com/repo.git",
			},
			expectedAddress: "https://example.com/repo.git",
		},
		"version 1 keeps correct address over legacy typo": {
			version: 1,
			rawState: map[string]interface{}{
				"migration_clone_addresse": "https://legacy.example.com/repo.git",
				"migration_clone_address":  "https://example.com/repo.git",
			},
			expectedAddress: "https://example.com/repo.git",
		},
		"version 1 leaves address empty without legacy typo": {
			version: 1,
			rawState: map[string]interface{}{
				"migration_clone_address": "https://example.com/repo.git",
			},
			expectedAddress: "https://example.com/repo.git",
		},
		"version 0 copies legacy typo into empty address": {
			version: 0,
			rawState: map[string]interface{}{
				"migration_clone_addresse": "https://example.com/repo.git",
				"migration_clone_address":  "",
			},
			expectedAddress: "https://example.com/repo.git",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			upgrader, ok := upgraders[tc.version]
			if !ok {
				t.Fatalf("no state upgrader registered for version %d", tc.version)
			}

			if upgrader.PriorSchema == nil {
				t.Fatalf("state upgrader for version %d has no prior schema", tc.version)
			}

			rawJSON, err := json.Marshal(tc.rawState)
			if err != nil {
				t.Fatalf("marshalling raw state: %v", err)
			}

			priorStateValue, err := (&tfprotov6.RawState{JSON: rawJSON}).UnmarshalWithOpts(
				upgrader.PriorSchema.Type().TerraformType(ctx),
				tfprotov6.UnmarshalOpts{
					ValueFromJSONOpts: tftypes.ValueFromJSONOpts{
						IgnoreUndefinedAttributes: true,
					},
				},
			)
			if err != nil {
				t.Fatalf("unmarshalling prior state: %v", err)
			}

			req := resource.UpgradeStateRequest{
				State: &tfsdk.State{
					Raw:    priorStateValue,
					Schema: *upgrader.PriorSchema,
				},
			}
			resp := resource.UpgradeStateResponse{
				State: tfsdk.State{
					Schema: repositoryResourceSchema(),
				},
			}

			upgrader.StateUpgrader(ctx, req, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("state upgrade returned diagnostics: %v", resp.Diagnostics)
			}

			var data GiteaRepositoryResourceModel
			if diags := resp.State.Get(ctx, &data); diags.HasError() {
				t.Fatalf("reading upgraded state: %v", diags)
			}

			if actual := data.MigrationCloneAddress.ValueString(); actual != tc.expectedAddress {
				t.Fatalf("expected migration_clone_address %q, got %q", tc.expectedAddress, actual)
			}
		})
	}
}

func TestSetRepoResourceDataUsesRepositoryFields(t *testing.T) {
	data := GiteaRepositoryResourceModel{
		Username:                  types.StringValue("stale-owner"),
		Name:                      types.StringValue("stale-name"),
		Description:               types.StringValue("stale-description"),
		Private:                   types.BoolValue(false),
		RepoTemplate:              types.BoolValue(false),
		Mirror:                    types.BoolValue(false),
		HasIssues:                 types.BoolValue(false),
		HasWiki:                   types.BoolValue(false),
		HasPullRequests:           types.BoolValue(false),
		HasProjects:               types.BoolValue(false),
		IgnoreWhitespaceConflicts: types.BoolValue(false),
		AllowMerge:                types.BoolValue(false),
		AllowRebase:               types.BoolValue(false),
		AllowRebaseMerge:          types.BoolValue(false),
		AllowSquash:               types.BoolValue(false),
		Archived:                  types.BoolValue(false),
		AllowManualMerge:          types.BoolValue(false),
		AutodetectManualMerge:     types.BoolValue(false),
		MigrationMirrorInterval:   types.StringValue("0s"),
	}

	repo := &gitea.Repository{
		ID:                        88,
		Owner:                     &gitea.User{UserName: "api-owner"},
		Name:                      "api-name",
		Description:               "api-description",
		FullName:                  "api-owner/api-name",
		Private:                   true,
		Fork:                      true,
		Template:                  true,
		Mirror:                    true,
		Size:                      12,
		HTMLURL:                   "https://gitea.example.com/api-owner/api-name",
		SSHURL:                    "ssh://gitea.example.com/api-owner/api-name.git",
		CloneURL:                  "https://gitea.example.com/api-owner/api-name.git",
		Website:                   "https://example.com",
		Stars:                     4,
		Forks:                     5,
		Watchers:                  6,
		OpenIssues:                7,
		DefaultBranch:             "main",
		Created:                   time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC),
		Updated:                   time.Date(2024, time.March, 4, 5, 6, 7, 0, time.UTC),
		Permissions:               &gitea.Permission{Admin: true, Push: false, Pull: true},
		HasIssues:                 true,
		HasWiki:                   true,
		HasPullRequests:           true,
		HasProjects:               true,
		IgnoreWhitespaceConflicts: true,
		AllowMerge:                true,
		AllowRebase:               false,
		AllowRebaseMerge:          true,
		AllowSquash:               false,
		Archived:                  true,
		MirrorInterval:            "8h0m0s",
		DefaultMergeStyle:         gitea.MergeStyleRebaseMerge,
	}

	setRepoResourceData(repo, &data)

	if got := data.DefaultMergeStyle.ValueString(); got != "rebase-merge" {
		t.Fatalf("expected default_merge_style rebase-merge, got %q", got)
	}
	if got := data.Username.ValueString(); got != "api-owner" {
		t.Fatalf("expected owner api-owner, got %q", got)
	}
	if got := data.Name.ValueString(); got != "api-name" {
		t.Fatalf("expected repo name api-name, got %q", got)
	}
	if got := data.Description.ValueString(); got != "api-description" {
		t.Fatalf("expected description from repo, got %q", got)
	}
	if got := data.RepoTemplate.ValueBool(); !got {
		t.Fatalf("expected template to be true")
	}
	if got := data.Mirror.ValueBool(); !got {
		t.Fatalf("expected mirror to be true")
	}
	if got := data.HasIssues.ValueBool(); !got {
		t.Fatalf("expected has_issues to be true")
	}
	if got := data.HasWiki.ValueBool(); !got {
		t.Fatalf("expected has_wiki to be true")
	}
	if got := data.HasPullRequests.ValueBool(); !got {
		t.Fatalf("expected has_pull_requests to be true")
	}
	if got := data.HasProjects.ValueBool(); !got {
		t.Fatalf("expected has_projects to be true")
	}
	if got := data.IgnoreWhitespaceConflicts.ValueBool(); !got {
		t.Fatalf("expected ignore_whitespace_conflicts to be true")
	}
	if got := data.AllowMerge.ValueBool(); !got {
		t.Fatalf("expected allow_merge_commits to be true")
	}
	if got := data.AllowRebase.ValueBool(); got {
		t.Fatalf("expected allow_rebase to be false")
	}
	if got := data.AllowRebaseMerge.ValueBool(); !got {
		t.Fatalf("expected allow_rebase_explicit to be true")
	}
	if got := data.AllowSquash.ValueBool(); got {
		t.Fatalf("expected allow_squash_merge to be false")
	}
	if got := data.Archived.ValueBool(); !got {
		t.Fatalf("expected archived to be true")
	}
	if got := data.MigrationMirrorInterval.ValueString(); got != "8h0m0s" {
		t.Fatalf("expected mirror interval from repo, got %q", got)
	}
	if got := data.PermissionAdmin.ValueBool(); !got {
		t.Fatalf("expected permission_admin to be true")
	}
	if got := data.PermissionPull.ValueBool(); !got {
		t.Fatalf("expected permission_pull to be true")
	}
	if got := data.AllowManualMerge.ValueBool(); got {
		t.Fatalf("expected allow_manual_merge to remain sticky false")
	}
	if got := data.AutodetectManualMerge.ValueBool(); got {
		t.Fatalf("expected autodetect_manual_merge to remain sticky false")
	}
}

func TestNormalizeLegacyTimestamp(t *testing.T) {
	tests := map[string]string{
		"2006-01-02 15:04:05 +0000 UTC": "2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05Z":          "2006-01-02T15:04:05Z",
		"":                              "",
	}

	for input, expected := range tests {
		got := normalizeLegacyTimestamp(types.StringValue(input)).ValueString()
		if got != expected {
			t.Fatalf("normalizeLegacyTimestamp(%q) = %q, expected %q", input, got, expected)
		}
	}
}
