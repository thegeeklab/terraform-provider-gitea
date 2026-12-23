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
	if got := data.Permission.ValueString(); got != string(gitea.AccessModeNone) {
		t.Fatalf("expected permission none for units_map team, got %q", got)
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

func TestSetTeamResourceDataUsesTeamPermissionWithoutUnitsMap(t *testing.T) {
	var data GiteaTeamResourceModel

	team := &gitea.Team{
		ID:         21,
		Name:       "api-team",
		Permission: gitea.AccessModeAdmin,
	}

	setTeamResourceData(context.Background(), team, nil, &data)

	if got := data.Permission.ValueString(); got != string(gitea.AccessModeAdmin) {
		t.Fatalf("expected permission admin, got %q", got)
	}
}

func TestNormalizeTeamUnitsPreservesOrderWhenSetMatches(t *testing.T) {
	desired := types.StringValue("[repo.wiki repo.ext_wiki repo.ext_issues repo.code]")
	apiUnits := []gitea.RepoUnitType{
		gitea.RepoUnitExtIssues,
		gitea.RepoUnitCode,
		gitea.RepoUnitWiki,
		gitea.RepoUnitExtWiki,
	}

	got := normalizeTeamUnits(desired, apiUnits)
	if got.ValueString() != desired.ValueString() {
		t.Fatalf("expected units %q to be preserved, got %q", desired.ValueString(), got.ValueString())
	}
}

func TestNormalizeTeamUnitsSortsWhenSetDiffers(t *testing.T) {
	desired := types.StringValue("[repo.code]")
	apiUnits := []gitea.RepoUnitType{
		gitea.RepoUnitWiki,
		gitea.RepoUnitExtIssues,
		gitea.RepoUnitCode,
	}

	got := normalizeTeamUnits(desired, apiUnits)
	want := "[repo.code repo.ext_issues repo.wiki]"
	if got.ValueString() != want {
		t.Fatalf("expected units %q, got %q", want, got.ValueString())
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

func TestTeamPermissionOption(t *testing.T) {
	unitsMap := map[string]string{"repo.code": "read"}

	tests := []struct {
		name       string
		permission string
		unitsMap   map[string]string
		want       gitea.AccessMode
		wantErr    bool
	}{
		{
			name:       "read",
			permission: "read",
			want:       gitea.AccessModeRead,
		},
		{
			name:       "write",
			permission: "write",
			want:       gitea.AccessModeWrite,
		},
		{
			name:       "admin",
			permission: "admin",
			want:       gitea.AccessModeAdmin,
		},
		{
			name:       "none with units_map uses SDK-compatible value",
			permission: "none",
			unitsMap:   unitsMap,
			want:       gitea.AccessModeRead,
		},
		{
			name:       "non-none with units_map is rejected",
			permission: "write",
			unitsMap:   unitsMap,
			wantErr:    true,
		},
		{
			name:       "none without units_map is rejected",
			permission: "none",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := teamPermissionOption(tt.permission, tt.unitsMap)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("teamPermissionOption(%q) = %q, want %q", tt.permission, got, tt.want)
			}
		})
	}
}

func TestBuildTeamUnitsWithUnitsMapDoesNotSetUnits(t *testing.T) {
	unitsMap, _ := types.MapValue(types.StringType, map[string]attr.Value{
		"repo.code":   types.StringValue("write"),
		"repo.issues": types.StringValue("read"),
		"repo.wiki":   types.StringValue("none"),
	})
	data := GiteaTeamResourceModel{
		GiteaTeamResourceModelV0: GiteaTeamResourceModelV0{
			UnitsMap: unitsMap,
		},
	}

	units, gotUnitsMap := buildTeamUnits(context.Background(), data)

	if len(units) != 0 {
		t.Fatalf("expected no units when units_map is set, got %#v", units)
	}
	if gotUnitsMap["repo.code"] != "write" || gotUnitsMap["repo.issues"] != "read" || gotUnitsMap["repo.wiki"] != "none" {
		t.Fatalf("unexpected units_map: %#v", gotUnitsMap)
	}
}

func testTeamTerraformValue(t *testing.T, ctx context.Context, raw map[string]interface{}) tftypes.Value {
	t.Helper()

	rawJSON, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("marshalling test data: %v", err)
	}

	value, err := (&tfprotov6.RawState{JSON: rawJSON}).UnmarshalWithOpts(
		teamResourceSchema().Type().TerraformType(ctx),
		tfprotov6.UnmarshalOpts{
			ValueFromJSONOpts: tftypes.ValueFromJSONOpts{
				IgnoreUndefinedAttributes: true,
			},
		},
	)
	if err != nil {
		t.Fatalf("unmarshalling test data: %v", err)
	}

	return value
}

func TestTeamResourceValidateConfigRejectsPermissionWithUnitsMap(t *testing.T) {
	ctx := context.Background()
	resourceInstance := &GiteaTeamResource{}

	tests := []struct {
		name    string
		raw     map[string]interface{}
		wantErr bool
	}{
		{
			name: "explicit permission with units_map",
			raw: map[string]interface{}{
				"permission": "write",
				"units_map":  map[string]string{"repo.code": "write"},
			},
			wantErr: true,
		},
		{
			name: "none permission with units_map",
			raw: map[string]interface{}{
				"permission": "none",
				"units_map":  map[string]string{"repo.code": "write"},
			},
		},
		{
			name: "omitted permission with units_map",
			raw: map[string]interface{}{
				"units_map": map[string]string{"repo.code": "write"},
			},
		},
		{
			name: "read permission without units_map",
			raw: map[string]interface{}{
				"permission": "read",
			},
		},
		{
			name: "none permission without units_map",
			raw: map[string]interface{}{
				"permission": "none",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := resource.ValidateConfigRequest{
				Config: tfsdk.Config{
					Raw:    testTeamTerraformValue(t, ctx, tt.raw),
					Schema: teamResourceSchema(),
				},
			}
			resp := &resource.ValidateConfigResponse{}

			resourceInstance.ValidateConfig(ctx, req, resp)

			if gotErr := resp.Diagnostics.HasError(); gotErr != tt.wantErr {
				t.Fatalf("ValidateConfig() error = %v, want %v: %v", gotErr, tt.wantErr, resp.Diagnostics)
			}
		})
	}
}

func TestTeamResourceModifyPlanNormalizesPermissionForUnitsMap(t *testing.T) {
	ctx := context.Background()
	resourceInstance := &GiteaTeamResource{}

	tests := []struct {
		name           string
		raw            map[string]interface{}
		wantPermission string
	}{
		{
			name: "default read permission with units_map becomes none",
			raw: map[string]interface{}{
				"permission": "read",
				"units_map":  map[string]string{"repo.code": "write"},
			},
			wantPermission: "none",
		},
		{
			name: "none permission with units_map stays none",
			raw: map[string]interface{}{
				"permission": "none",
				"units_map":  map[string]string{"repo.code": "write"},
			},
			wantPermission: "none",
		},
		{
			name: "read permission without units_map stays read",
			raw: map[string]interface{}{
				"permission": "read",
			},
			wantPermission: "read",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := resource.ModifyPlanRequest{
				Plan: tfsdk.Plan{
					Raw:    testTeamTerraformValue(t, ctx, tt.raw),
					Schema: teamResourceSchema(),
				},
			}
			resp := &resource.ModifyPlanResponse{Plan: req.Plan}

			resourceInstance.ModifyPlan(ctx, req, resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("ModifyPlan() returned errors: %v", resp.Diagnostics)
			}

			var data GiteaTeamResourceModel
			if diags := resp.Plan.Get(ctx, &data); diags.HasError() {
				t.Fatalf("reading modified plan: %v", diags)
			}
			if got := data.Permission.ValueString(); got != tt.wantPermission {
				t.Fatalf("expected permission %q, got %q", tt.wantPermission, got)
			}
		})
	}
}
