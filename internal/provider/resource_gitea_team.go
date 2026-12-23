package provider

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &GiteaTeamResource{}
	_ resource.ResourceWithImportState    = &GiteaTeamResource{}
	_ resource.ResourceWithModifyPlan     = &GiteaTeamResource{}
	_ resource.ResourceWithUpgradeState   = &GiteaTeamResource{}
	_ resource.ResourceWithValidateConfig = &GiteaTeamResource{}
)

func NewGiteaTeamResource() resource.Resource {
	return &GiteaTeamResource{}
}

type GiteaTeamResource struct {
	client *gitea.Client
}

type GiteaTeamResourceModel struct {
	GiteaTeamResourceModelV0
	Organization types.String `tfsdk:"organization"`
}

// GiteaTeamResourceModelV0 represents the resource state at schema version 0,
// before the `organisation` attribute was renamed to `organization`.
type GiteaTeamResourceModelV0 struct {
	ID                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Organisation           types.String `tfsdk:"organisation"`
	Description            types.String `tfsdk:"description"`
	Permission             types.String `tfsdk:"permission"`
	CanCreateRepos         types.Bool   `tfsdk:"can_create_repos"`
	IncludeAllRepositories types.Bool   `tfsdk:"include_all_repositories"`
	Units                  types.String `tfsdk:"units"`
	UnitsMap               types.Map    `tfsdk:"units_map"`
	Repositories           types.List   `tfsdk:"repositories"`
}

func (r *GiteaTeamResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team"
}

func (r *GiteaTeamResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = teamResourceSchema()
}

func (r *GiteaTeamResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data GiteaTeamResourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Permission.IsNull() || data.Permission.IsUnknown() {
		return
	}

	permission := data.Permission.ValueString()
	unitsMapSet := !data.UnitsMap.IsNull() && !data.UnitsMap.IsUnknown() && len(data.UnitsMap.Elements()) > 0

	if permission == string(gitea.AccessModeNone) {
		if !data.UnitsMap.IsUnknown() && !unitsMapSet {
			resp.Diagnostics.AddAttributeError(
				path.Root("permission"),
				"Invalid Team Permission",
				fmt.Sprintf("permission %q requires a non-empty units_map", permission),
			)
		}
		return
	}

	if unitsMapSet {
		resp.Diagnostics.AddAttributeError(
			path.Root("permission"),
			"Invalid Team Permission",
			fmt.Sprintf("permission %q is ignored by Gitea when units_map is set. Use permission = \"none\"", permission),
		)
	}
}

func (r *GiteaTeamResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var data GiteaTeamResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.UnitsMap.IsNull() || data.UnitsMap.IsUnknown() || len(data.UnitsMap.Elements()) == 0 {
		return
	}

	if data.Permission.IsNull() || data.Permission.IsUnknown() || data.Permission.ValueString() != string(gitea.AccessModeNone) {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("permission"), types.StringValue(string(gitea.AccessModeNone)))...)
	}
}

func teamResourceSchema() schema.Schema {
	return schema.Schema{
		Version:     1,
		Description: "`gitea_team` manages a team that is part of an organization.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The team ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the team.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"organization": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The organization which this team is part of.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("organisation")),
				},
			},
			"organisation": schema.StringAttribute{
				Optional:           true,
				Computed:           true,
				DeprecationMessage: "Use `organization` instead.",
				Description:        "The organization which this team is part of.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("organization")),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "The description of the team.",
			},
			"permission": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("read"),
				Description: "The permissions associated with this team.\n" +
					"Can be `none`, `read`, `write`, `admin` or `owner`. When `units_map` is set, permission must be omitted or `none`. " +
					"Gitea stores the team permission as `none`.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(gitea.AccessModeNone),
						string(gitea.AccessModeRead),
						string(gitea.AccessModeWrite),
						string(gitea.AccessModeAdmin),
						string(gitea.AccessModeOwner),
					),
				},
			},
			"can_create_repos": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the team members should be able to create repositories in the organization.",
			},
			"include_all_repositories": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the team members should have access to all repositories in the organization.",
			},
			"units": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("[repo.code, repo.issues, repo.ext_issues, repo.wiki, repo.pulls, repo.releases, repo.projects, repo.ext_wiki, repo.actions, repo.packages]"),
				Description: "The repository unit types that team members are allowed to use.\n" +
					"Can be `repo.code`, `repo.issues`, `repo.ext_issues`, `repo.wiki`, `repo.pulls`, `repo.releases`, `repo.projects`, `repo.ext_wiki`, `repo.actions` and/or `repo.packages`.",
			},
			"units_map": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "The map of repository units to their permissions.\n" +
					"Use `none` to disable a unit, `read` or `write` to enable it with specific access. " +
					"This is distinct from the team-level `permission` attribute, which sets the overall team permission.",
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Map{
					mapvalidator.KeysAre(
						stringvalidator.OneOf(
							string(gitea.RepoUnitCode),
							string(gitea.RepoUnitIssues),
							string(gitea.RepoUnitExtIssues),
							string(gitea.RepoUnitWiki),
							string(gitea.RepoUnitPulls),
							string(gitea.RepoUnitReleases),
							string(gitea.RepoUnitExtWiki),
							string(gitea.RepoUnitProjects),
							string(gitea.RepoUnitActions),
							string(gitea.RepoUnitPackages),
						),
					),
					mapvalidator.ValueStringsAre(
						stringvalidator.OneOf("none", "read", "write"),
					),
				},
			},
			"repositories": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "The list of repositories that should be part of this team.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *GiteaTeamResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	priorSchema := teamResourceSchemaV0()

	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &priorSchema,
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var data GiteaTeamResourceModelV0

				resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
				if resp.Diagnostics.HasError() {
					return
				}

				resp.Diagnostics.Append(resp.State.Set(ctx, GiteaTeamResourceModel{
					GiteaTeamResourceModelV0: data,
					Organization:             data.Organisation,
				})...)
			},
		},
	}
}

// teamResourceSchemaV0 returns the schema as it existed at state version 0,
// before the `organisation` attribute was renamed to `organization`. It is
// frozen so that upgrading from version 0 keeps working after future schema
// versions are introduced.
func teamResourceSchemaV0() schema.Schema {
	s := teamResourceSchema()
	s.Version = 0

	delete(s.Attributes, "organization")

	s.Attributes["organisation"] = schema.StringAttribute{
		Required:    true,
		Description: "The organization which this team is part of.",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}

	return s
}

func teamOrganization(data GiteaTeamResourceModel) string {
	return resolveOrganization(data.Organization, data.Organisation)
}

func (r *GiteaTeamResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*gitea.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *gitea.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *GiteaTeamResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaTeamResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	units, unitsMap := buildTeamUnits(ctx, data)

	permission, err := teamPermissionOption(data.Permission.ValueString(), unitsMap)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("permission"), "Invalid team permission", err.Error())
		return
	}

	opts := gitea.CreateTeamOption{
		Name:                    data.Name.ValueString(),
		Description:             data.Description.ValueString(),
		Permission:              permission,
		CanCreateOrgRepo:        data.CanCreateRepos.ValueBool(),
		IncludesAllRepositories: data.IncludeAllRepositories.ValueBool(),
		Units:                   units,
		UnitsMap:                unitsMap,
	}

	team, _, err := r.client.CreateTeam(teamOrganization(data), opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create team", err.Error())
		return
	}

	if !data.IncludeAllRepositories.ValueBool() {
		if err := r.setTeamRepositories(team, teamOrganization(data), listToStringSlice(ctx, data.Repositories), false); err != nil {
			resp.Diagnostics.AddError("Failed to set team repositories", err.Error())
			return
		}
	}

	repositories, err := getTeamRepositoryNames(r.client, team.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team repositories", err.Error())
		return
	}

	resp.Diagnostics.Append(setTeamResourceData(ctx, team, repositories, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTeamResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaTeamResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse team ID", err.Error())
		return
	}

	team, respGet, err := r.client.GetTeam(id)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read team", err.Error())
		return
	}

	repositories, err := getTeamRepositoryNames(r.client, team.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team repositories", err.Error())
		return
	}

	resp.Diagnostics.Append(setTeamResourceData(ctx, team, repositories, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTeamResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaTeamResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse team ID", err.Error())
		return
	}

	team, respGet, err := r.client.GetTeam(id)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			r.createFromModel(ctx, data, resp)
			return
		}
		resp.Diagnostics.AddError("Failed to read team", err.Error())
		return
	}

	description := data.Description.ValueString()
	canCreateRepo := data.CanCreateRepos.ValueBool()
	includeAllRepos := data.IncludeAllRepositories.ValueBool()

	units, unitsMap := buildTeamUnits(ctx, data)

	permission, err := teamPermissionOption(data.Permission.ValueString(), unitsMap)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("permission"), "Invalid team permission", err.Error())
		return
	}

	opts := gitea.EditTeamOption{
		Name:                    data.Name.ValueString(),
		Description:             &description,
		Permission:              permission,
		CanCreateOrgRepo:        &canCreateRepo,
		IncludesAllRepositories: &includeAllRepos,
		Units:                   units,
		UnitsMap:                unitsMap,
	}

	if _, err := r.client.EditTeam(id, opts); err != nil {
		resp.Diagnostics.AddError("Failed to update team", err.Error())
		return
	}

	if !includeAllRepos {
		if err := r.setTeamRepositories(team, teamOrganization(data), listToStringSlice(ctx, data.Repositories), true); err != nil {
			resp.Diagnostics.AddError("Failed to set team repositories", err.Error())
			return
		}
	}

	team, _, err = r.client.GetTeam(id)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team", err.Error())
		return
	}

	repositories, err := getTeamRepositoryNames(r.client, team.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team repositories", err.Error())
		return
	}

	resp.Diagnostics.Append(setTeamResourceData(ctx, team, repositories, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTeamResource) createFromModel(ctx context.Context, data GiteaTeamResourceModel, resp *resource.UpdateResponse) {
	units, unitsMap := buildTeamUnits(ctx, data)

	permission, err := teamPermissionOption(data.Permission.ValueString(), unitsMap)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("permission"), "Invalid team permission", err.Error())
		return
	}

	opts := gitea.CreateTeamOption{
		Name:                    data.Name.ValueString(),
		Description:             data.Description.ValueString(),
		Permission:              permission,
		CanCreateOrgRepo:        data.CanCreateRepos.ValueBool(),
		IncludesAllRepositories: data.IncludeAllRepositories.ValueBool(),
		Units:                   units,
		UnitsMap:                unitsMap,
	}

	team, _, err := r.client.CreateTeam(teamOrganization(data), opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create team", err.Error())
		return
	}

	if !data.IncludeAllRepositories.ValueBool() {
		if err := r.setTeamRepositories(team, teamOrganization(data), listToStringSlice(ctx, data.Repositories), false); err != nil {
			resp.Diagnostics.AddError("Failed to set team repositories", err.Error())
			return
		}
	}

	repositories, err := getTeamRepositoryNames(r.client, team.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team repositories", err.Error())
		return
	}

	resp.Diagnostics.Append(setTeamResourceData(ctx, team, repositories, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTeamResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaTeamResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse team ID", err.Error())
		return
	}

	respDelete, err := r.client.DeleteTeam(id)
	if err != nil && (respDelete == nil || respDelete.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Failed to delete team", err.Error())
	}
}

func (r *GiteaTeamResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *GiteaTeamResource) setTeamRepositories(team *gitea.Team, org string, desired []string, update bool) error {
	repositories := make(map[string]bool)
	for _, repo := range desired {
		if repo != "" {
			repositories[repo] = true
		}
	}

	if update {
		for page := 1; page <= maxPaginatedPages; page++ {
			existingRepositories, _, err := r.client.ListTeamRepositories(team.ID, gitea.ListTeamRepositoriesOptions{
				ListOptions: gitea.ListOptions{
					Page:     page,
					PageSize: 50,
				},
			})
			if err != nil {
				return fmt.Errorf("error listing team repositories: %w", err)
			}
			if len(existingRepositories) == 0 {
				break
			}

			for _, exr := range existingRepositories {
				_, exists := repositories[exr.Name]
				if exists {
					repositories[exr.Name] = false
				} else {
					if _, err := r.client.RemoveTeamRepository(team.ID, org, exr.Name); err != nil {
						return fmt.Errorf("error removing team repository %q: %w", exr.Name, err)
					}
				}
			}
		}
	}

	for repo, flag := range repositories {
		if flag {
			if _, err := r.client.AddTeamRepository(team.ID, org, repo); err != nil {
				return fmt.Errorf("error adding team repository %q: %w", repo, err)
			}
		}
	}

	return nil
}

var teamUnitTypes = []struct {
	key  string
	enum gitea.RepoUnitType
}{
	{"repo.code", gitea.RepoUnitCode},
	{"repo.issues", gitea.RepoUnitIssues},
	{"repo.ext_issues", gitea.RepoUnitExtIssues},
	{"repo.wiki", gitea.RepoUnitWiki},
	{"repo.pulls", gitea.RepoUnitPulls},
	{"repo.releases", gitea.RepoUnitReleases},
	{"repo.ext_wiki", gitea.RepoUnitExtWiki},
	{"repo.projects", gitea.RepoUnitProjects},
	{"repo.actions", gitea.RepoUnitActions},
	{"repo.packages", gitea.RepoUnitPackages},
}

func buildTeamUnits(ctx context.Context, data GiteaTeamResourceModel) ([]gitea.RepoUnitType, map[string]string) {
	var units []gitea.RepoUnitType
	var unitsMap map[string]string

	if !data.UnitsMap.IsNull() && !data.UnitsMap.IsUnknown() {
		unitsMap = make(map[string]string)

		for key, val := range data.UnitsMap.Elements() {
			permission := ""
			if v, ok := val.(types.String); ok {
				permission = v.ValueString()
			}
			unitsMap[key] = permission
		}
	} else {
		unitsString := data.Units.ValueString()
		for _, unit := range teamUnitTypes {
			if strings.Contains(unitsString, unit.key) {
				units = append(units, unit.enum)
			}
		}
	}

	return units, unitsMap
}

func normalizeTeamUnits(desired types.String, apiUnits []gitea.RepoUnitType) types.String {
	if !desired.IsNull() && !desired.IsUnknown() {
		desiredSet := make(map[string]bool)
		for _, unit := range teamUnitTypes {
			if strings.Contains(desired.ValueString(), unit.key) {
				desiredSet[unit.key] = true
			}
		}

		apiSet := make(map[string]bool, len(apiUnits))
		for _, unit := range apiUnits {
			apiSet[string(unit)] = true
		}

		if len(desiredSet) == len(apiSet) {
			matches := true
			for key := range apiSet {
				if !desiredSet[key] {
					matches = false
					break
				}
			}
			if matches {
				return desired
			}
		}
	}

	keys := make([]string, 0, len(apiUnits))
	for _, unit := range apiUnits {
		keys = append(keys, string(unit))
	}
	sort.Strings(keys)

	return types.StringValue(fmt.Sprintf("%v", keys))
}

func getTeamRepositoryNames(client *gitea.Client, teamID int64) ([]string, error) {
	repos, err := collectPaginated(func(page int) ([]*gitea.Repository, error) {
		items, _, callErr := client.ListTeamRepositories(teamID, gitea.ListTeamRepositoriesOptions{
			ListOptions: gitea.ListOptions{
				Page:     page,
				PageSize: 50,
			},
		})
		return items, callErr
	})
	if err != nil {
		return nil, err
	}

	repositories := make([]string, 0, len(repos))
	for _, repo := range repos {
		repositories = append(repositories, repo.Name)
	}

	sort.Strings(repositories)

	return repositories, nil
}

func setTeamResourceData(ctx context.Context, team *gitea.Team, repositories []string, data *GiteaTeamResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	if team.Organization != nil {
		data.Organization = types.StringValue(team.Organization.Name)
		data.Organisation = types.StringValue(team.Organization.Name)
	} else {
		data.Organization = types.StringValue("")
		if data.Organisation.IsNull() || data.Organisation.IsUnknown() {
			data.Organisation = types.StringValue("")
		}
	}

	data.ID = types.StringValue(fmt.Sprintf("%d", team.ID))
	data.CanCreateRepos = types.BoolValue(team.CanCreateOrgRepo)
	data.Description = types.StringValue(team.Description)
	data.Name = types.StringValue(team.Name)
	data.IncludeAllRepositories = types.BoolValue(team.IncludesAllRepositories)
	data.Units = normalizeTeamUnits(data.Units, team.Units)

	if !data.UnitsMap.IsNull() && !data.UnitsMap.IsUnknown() {
		stateMap := make(map[string]attr.Value, len(data.UnitsMap.Elements()))
		for key := range data.UnitsMap.Elements() {
			apiVal := "none"
			if team.UnitsMap != nil {
				if v, exists := team.UnitsMap[key]; exists {
					apiVal = v
				}
			}
			stateMap[key] = types.StringValue(apiVal)
		}
		unitsMap, d := types.MapValue(types.StringType, stateMap)
		diags.Append(d...)
		data.UnitsMap = unitsMap
	} else {
		data.UnitsMap = types.MapNull(types.StringType)
	}

	if len(data.UnitsMap.Elements()) > 0 {
		// Older Gitea versions derive the team permission from units_map
		// (MinUnitAccessMode), while newer versions store none. Normalize to
		// the plan value so both versions produce consistent state.
		data.Permission = types.StringValue(string(gitea.AccessModeNone))
	} else {
		data.Permission = types.StringValue(string(team.Permission))
	}

	data.Repositories = sortedStringSliceToListValue(ctx, repositories)

	return diags
}

func teamPermissionOption(permission string, unitsMap map[string]string) (gitea.AccessMode, error) {
	if len(unitsMap) > 0 {
		if permission != string(gitea.AccessModeNone) {
			return "", fmt.Errorf("permission %q is ignored when units_map is set. Use permission = \"none\"", permission)
		}

		// The SDK rejects AccessModeNone for teams even though Gitea supports it
		// for teams with granular units_map permissions. The top-level permission
		// is ignored when units_map is provided (newer Gitea stores none. Older
		// Gitea derives it from the unit permissions), so pass a value the SDK
		// accepts.
		return gitea.AccessModeRead, nil
	}

	if permission == string(gitea.AccessModeNone) {
		return "", fmt.Errorf("permission %q requires a non-empty units_map", permission)
	}

	return gitea.AccessMode(permission), nil
}
