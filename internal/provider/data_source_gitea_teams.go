package provider

import (
	"context"
	"fmt"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaTeamsDataSource{}

func NewGiteaTeamsDataSource() datasource.DataSource {
	return &GiteaTeamsDataSource{}
}

type GiteaTeamsDataSource struct {
	client *gitea.Client
}

type GiteaTeamsDataSourceModel struct {
	ID           types.String `tfsdk:"id"`
	Organization types.String `tfsdk:"organization"`
	Organisation types.String `tfsdk:"organisation"`
	Teams        types.List   `tfsdk:"teams"`
}

func (d *GiteaTeamsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_teams"
}

func (d *GiteaTeamsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists the teams of an organization.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
			},
			"organization": schema.StringAttribute{
				Optional:    true,
				Description: "The organization whose teams to list.",
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("organisation")),
				},
			},
			"organisation": schema.StringAttribute{
				Optional:           true,
				DeprecationMessage: "Use `organization` instead.",
				Description:        "The organization whose teams to list.",
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("organization")),
				},
			},
			"teams": schema.ListAttribute{
				Computed:    true,
				Description: "The list of teams.",
				ElementType: types.ObjectType{
					AttrTypes: teamModelType.AttrTypes,
				},
			},
		},
	}
}

func (d *GiteaTeamsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *GiteaTeamsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaTeamsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	org := resolveOrganization(data.Organization, data.Organisation)

	teams, err := collectPaginated(func(page int) ([]*gitea.Team, error) {
		items, _, err := d.client.ListOrgTeams(org, gitea.ListTeamsOptions{
			ListOptions: gitea.ListOptions{Page: page, PageSize: 50},
		})
		return items, err
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read teams", fmt.Sprintf("unable to list teams for org %q: %s", org, err.Error()))
		return
	}

	result := make([]teamModel, 0, len(teams))
	for _, team := range teams {
		if team == nil {
			continue
		}

		units := make([]string, 0, len(team.Units))
		for _, u := range team.Units {
			units = append(units, string(u))
		}

		result = append(result, teamModel{
			ID:                     types.Int64Value(team.ID),
			Name:                   types.StringValue(team.Name),
			Description:            types.StringValue(team.Description),
			Permission:             types.StringValue(string(team.Permission)),
			CanCreateRepos:         types.BoolValue(team.CanCreateOrgRepo),
			IncludeAllRepositories: types.BoolValue(team.IncludesAllRepositories),
			Units:                  stringSliceToListValue(ctx, units),
		})
	}

	teamsList, diags := types.ListValueFrom(ctx, teamModelType, result)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(fmt.Sprintf("org:%s:teams", org))
	data.Teams = teamsList

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
