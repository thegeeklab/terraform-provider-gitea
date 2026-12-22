package provider

import (
	"context"
	"fmt"
	"strconv"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaTeamMembersDataSource{}

func NewGiteaTeamMembersDataSource() datasource.DataSource {
	return &GiteaTeamMembersDataSource{}
}

type GiteaTeamMembersDataSource struct {
	client *gitea.Client
}

type GiteaTeamMembersDataSourceModel struct {
	ID      types.String `tfsdk:"id"`
	TeamID  types.Int64  `tfsdk:"team_id"`
	Members types.List   `tfsdk:"members"`
}

func (d *GiteaTeamMembersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_members"
}

func (d *GiteaTeamMembersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists the members of a team.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
			},
			"team_id": schema.Int64Attribute{
				Required:    true,
				Description: "The ID of the team.",
			},
			"members": schema.ListAttribute{
				Computed:    true,
				Description: "The list of team members.",
				ElementType: types.ObjectType{
					AttrTypes: userModelType.AttrTypes,
				},
			},
		},
	}
}

func (d *GiteaTeamMembersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *GiteaTeamMembersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaTeamMembersDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	teamID := data.TeamID.ValueInt64()

	members, err := collectPaginated(func(page int) ([]*gitea.User, error) {
		items, _, err := d.client.ListTeamMembers(teamID, gitea.ListTeamMembersOptions{
			ListOptions: gitea.ListOptions{Page: page, PageSize: 50},
		})
		return items, err
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team members", fmt.Sprintf("unable to list members for team %d: %s", teamID, err.Error()))
		return
	}

	membersList, diags := usersListValue(ctx, members)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(fmt.Sprintf("team:%s:members", strconv.FormatInt(teamID, 10)))
	data.Members = membersList

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
