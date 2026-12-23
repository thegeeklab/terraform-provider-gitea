package provider

import (
	"context"
	"fmt"
	"strconv"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaTeamDataSource{}

func NewGiteaTeamDataSource() datasource.DataSource {
	return &GiteaTeamDataSource{}
}

type GiteaTeamDataSource struct {
	client *gitea.Client
}

type GiteaTeamDataSourceModel struct {
	ID                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Organization           types.String `tfsdk:"organization"`
	Organisation           types.String `tfsdk:"organisation"`
	Description            types.String `tfsdk:"description"`
	Permission             types.String `tfsdk:"permission"`
	CanCreateRepos         types.Bool   `tfsdk:"can_create_repos"`
	IncludeAllRepositories types.Bool   `tfsdk:"include_all_repositories"`
	Units                  types.List   `tfsdk:"units"`
	UnitsMap               types.Map    `tfsdk:"units_map"`
}

func (d *GiteaTeamDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team"
}

func (d *GiteaTeamDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Gets a single team.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "The team ID.",
				Validators: []validator.String{
					validateIntegerString{},
				},
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "The team name.",
			},
			"organization": schema.StringAttribute{
				Computed:    true,
				Description: "The organization name.",
			},
			"organisation": schema.StringAttribute{
				Computed:           true,
				DeprecationMessage: "Use `organization` instead.",
				Description:        "The organization name.",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "The team description.",
			},
			"permission": schema.StringAttribute{
				Computed:    true,
				Description: "The team permission.",
			},
			"can_create_repos": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the team can create repositories.",
			},
			"include_all_repositories": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the team includes all repositories.",
			},
			"units": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "The repository units enabled for the team.",
			},
			"units_map": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "The map of repository units to their permissions.",
			},
		},
	}
}

func (d *GiteaTeamDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*gitea.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *gitea.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = client
}

func (d *GiteaTeamDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaTeamDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team", fmt.Sprintf("invalid team ID %q: %s", data.ID.ValueString(), err.Error()))
		return
	}

	team, _, err := d.client.GetTeam(id)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team", fmt.Sprintf("unable to retrieve team %d: %s", id, err.Error()))
		return
	}

	data.ID = types.StringValue(fmt.Sprintf("%d", team.ID))
	data.Name = types.StringValue(team.Name)
	data.Description = types.StringValue(team.Description)
	data.Permission = types.StringValue(string(team.Permission))
	data.CanCreateRepos = types.BoolValue(team.CanCreateOrgRepo)
	data.IncludeAllRepositories = types.BoolValue(team.IncludesAllRepositories)

	if team.Organization != nil {
		data.Organization = types.StringValue(team.Organization.Name)
		data.Organisation = types.StringValue(team.Organization.Name)
	} else {
		data.Organization = types.StringValue("")
		data.Organisation = types.StringValue("")
	}

	units := make([]string, 0, len(team.Units))
	for _, u := range team.Units {
		units = append(units, string(u))
	}
	data.Units = stringSliceToListValue(ctx, units)

	unitsMap, diags := types.MapValueFrom(ctx, types.StringType, team.UnitsMap)
	resp.Diagnostics.Append(diags...)
	data.UnitsMap = unitsMap

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
