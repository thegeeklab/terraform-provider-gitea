package provider

import (
	"context"
	"reflect"
	"testing"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestSetTeamResourceDataUsesTeamFields(t *testing.T) {
	unitsMap, _ := types.MapValue(types.StringType, map[string]attr.Value{"repo.code": types.StringValue("read")})

	data := GiteaTeamResourceModel{
		Organisation:           types.StringValue("stale-org"),
		Name:                   types.StringValue("stale-team"),
		Description:            types.StringValue("stale-description"),
		Permission:             types.StringValue("read"),
		CanCreateRepos:         types.BoolValue(true),
		IncludeAllRepositories: types.BoolValue(false),
		Units:                  types.StringValue("stale-units"),
		UnitsMap:               unitsMap,
		Repositories:           stringSliceToListValue(context.Background(), []string{"stale"}),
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

	if got := data.Organisation.ValueString(); got != "api-org" {
		t.Fatalf("expected organisation api-org, got %q", got)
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
