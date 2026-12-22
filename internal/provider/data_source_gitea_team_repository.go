package provider

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaTeamRepositoryDataSource{}

func NewGiteaTeamRepositoryDataSource() datasource.DataSource {
	return &GiteaTeamRepositoryDataSource{}
}

type GiteaTeamRepositoryDataSource struct {
	client *gitea.Client
}

type GiteaTeamRepositoryDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	TeamID          types.Int64  `tfsdk:"team_id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	FullName        types.String `tfsdk:"full_name"`
	Private         types.Bool   `tfsdk:"private"`
	HTMLURL         types.String `tfsdk:"html_url"`
	DefaultBranch   types.String `tfsdk:"default_branch"`
}

func (d *GiteaTeamRepositoryDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_repository"
}

func (d *GiteaTeamRepositoryDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Gets a repository attached to a team.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
			},
			"team_id": schema.Int64Attribute{
				Required:    true,
				Description: "The team ID.",
			},
			repositoryOwnerField: schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
			},
			repositoryNameField: schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"full_name": schema.StringAttribute{
				Computed:    true,
				Description: "The full name of the repository.",
			},
			"private": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the repository is private.",
			},
			"html_url": schema.StringAttribute{
				Computed:    true,
				Description: "The HTML URL of the repository.",
			},
			"default_branch": schema.StringAttribute{
				Computed:    true,
				Description: "The default branch of the repository.",
			},
		},
	}
}

func (d *GiteaTeamRepositoryDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaTeamRepositoryDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaTeamRepositoryDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	teamID := data.TeamID.ValueInt64()
	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repoName := strings.ToLower(data.Repository.ValueString())

	repo, respGet, err := d.client.GetTeamRepository(teamID, owner, repoName)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.Diagnostics.AddError("Failed to read team repository", fmt.Sprintf("repository %s/%s is not attached to team %d", owner, repoName, teamID))
			return
		}
		resp.Diagnostics.AddError("Failed to read team repository", err.Error())
		return
	}

	data.ID = types.StringValue(fmt.Sprintf("%d", repo.ID))
	data.FullName = types.StringValue(repo.FullName)
	data.Private = types.BoolValue(repo.Private)
	data.HTMLURL = types.StringValue(repo.HTMLURL)
	data.DefaultBranch = types.StringValue(repo.DefaultBranch)

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
