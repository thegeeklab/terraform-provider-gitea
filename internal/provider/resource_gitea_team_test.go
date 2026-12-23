package provider

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestSetTeamResourceDataUsesTeamFields(t *testing.T) {
	unitsMap, _ := types.MapValue(types.StringType, map[string]attr.Value{"repo.code": types.StringValue("read")})

	data := GiteaTeamResourceModel{
		GiteaTeamResourceModelV0: GiteaTeamResourceModelV0{
			Organisation:           types.StringValue("stale-org"),
			Name:                   types.StringValue("stale-team"),
			Description:            types.StringValue("stale-description"),
			Permission:             types.StringValue("read"),
			CanCreateRepos:         types.BoolValue(true),
			IncludeAllRepositories: types.BoolValue(false),
			Units:                  types.StringValue("stale-units"),
			UnitsMap:               unitsMap,
			Repositories:           stringSliceToListValue(context.Background(), []string{"stale"}),
		},
		Organization: types.StringValue("stale-org"),
	}

	team := &gitea.Team{
		ID:                      21,
		Name:                    "api-team",
		Description:             "api-description",
		Organization:            &gitea.Organization{Name: "api-org"},
		Permission:              gitea.AccessModeAdmin,
		CanCreateOrgRepo:        false,
		IncludesAllRepositories: true,
		Units: []gitea.RepoUnitType{
			gitea.RepoUnitCode,
			gitea.RepoUnitProjects,
		},
		UnitsMap: map[string]string{
			"repo.code": "write",
		},
	}

	setTeamResourceData(context.Background(), team, []string{"zeta", "alpha"}, &data)

	if got := data.Organization.ValueString(); got != "api-org" {
		t.Fatalf("expected organization api-org, got %q", got)
	}
	if got := data.Organisation.ValueString(); got != "api-org" {
		t.Fatalf("expected deprecated organisation api-org, got %q", got)
	}
	if got := data.Name.ValueString(); got != "api-team" {
		t.Fatalf("expected team name api-team, got %q", got)
	}
	if got := data.Description.ValueString(); got != "api-description" {
		t.Fatalf("expected description from team, got %q", got)
	}
	if got := data.Permission.ValueString(); got != string(gitea.AccessModeAdmin) {
		t.Fatalf("expected permission admin, got %q", got)
	}
	if got := data.CanCreateRepos.ValueBool(); got {
		t.Fatalf("expected can_create_repos to be false")
	}
	if got := data.IncludeAllRepositories.ValueBool(); !got {
		t.Fatalf("expected include_all_repositories to be true")
	}
	if got := data.Units.ValueString(); got != "[repo.code repo.projects]" {
		t.Fatalf("expected units from team, got %q", got)
	}

	gotUnitsMap := data.UnitsMap
	if gotUnitsMap.IsNull() {
		t.Fatal("expected units_map to be set")
	}
	codeValue, ok := gotUnitsMap.Elements()["repo.code"].(types.String)
	if !ok {
		t.Fatal("expected units_map['repo.code'] to be a string value")
	}
	if gotPermission := codeValue.ValueString(); gotPermission != "write" {
		t.Fatalf("expected units_map['repo.code'] to be 'write', got %q", gotPermission)
	}

	if got := listToStringSlice(context.Background(), data.Repositories); !reflect.DeepEqual(got, []string{"alpha", "zeta"}) {
		t.Fatalf("expected repositories from API and sorted, got %#v", got)
	}
}

func TestTeamResourceUpgradeStateMigratesOrganisation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	upgraders := (&GiteaTeamResource{}).UpgradeState(ctx)

	testCases := map[string]struct {
		rawState    map[string]interface{}
		expectedOrg string
	}{
		"migrates organisation into organization": {
			rawState: map[string]interface{}{
				"organisation": "api-org",
			},
			expectedOrg: "api-org",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			upgrader, ok := upgraders[0]
			if !ok {
				t.Fatal("no state upgrader registered for version 0")
			}

			if upgrader.PriorSchema == nil {
				t.Fatal("state upgrader for version 0 has no prior schema")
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
					Schema: teamResourceSchema(),
				},
			}

			upgrader.StateUpgrader(ctx, req, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("state upgrade returned diagnostics: %v", resp.Diagnostics)
			}

			var data GiteaTeamResourceModel
			if diags := resp.State.Get(ctx, &data); diags.HasError() {
				t.Fatalf("reading upgraded state: %v", diags)
			}

			if actual := data.Organization.ValueString(); actual != tc.expectedOrg {
				t.Fatalf("expected organization %q, got %q", tc.expectedOrg, actual)
			}
		})
	}
}
