package provider

import (
	"context"
	"fmt"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaRepoDataSource{}

func NewGiteaRepoDataSource() datasource.DataSource {
	return &GiteaRepoDataSource{}
}

type GiteaRepoDataSource struct {
	client *gitea.Client
}

type GiteaRepoDataSourceModel struct {
	ID                types.String `tfsdk:"id"`
	Username          types.String `tfsdk:"username"`
	Name              types.String `tfsdk:"name"`
	FullName          types.String `tfsdk:"full_name"`
	Description       types.String `tfsdk:"description"`
	Private           types.Bool   `tfsdk:"private"`
	Fork              types.Bool   `tfsdk:"fork"`
	Mirror            types.Bool   `tfsdk:"mirror"`
	Size              types.Int64  `tfsdk:"size"`
	HTMLURL           types.String `tfsdk:"html_url"`
	SSHURL            types.String `tfsdk:"ssh_url"`
	CloneURL          types.String `tfsdk:"clone_url"`
	Website           types.String `tfsdk:"website"`
	Stars             types.Int64  `tfsdk:"stars"`
	Forks             types.Int64  `tfsdk:"forks"`
	Watchers          types.Int64  `tfsdk:"watchers"`
	OpenIssueCount    types.Int64  `tfsdk:"open_issue_count"`
	DefaultBranch     types.String `tfsdk:"default_branch"`
	Created           types.String `tfsdk:"created"`
	Updated           types.String `tfsdk:"updated"`
	PermissionAdmin   types.Bool   `tfsdk:"permission_admin"`
	PermissionPush    types.Bool   `tfsdk:"permission_push"`
	PermissionPull    types.Bool   `tfsdk:"permission_pull"`
	DefaultMergeStyle types.String `tfsdk:"default_merge_style"`
}

func (d *GiteaRepoDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo"
}

func (d *GiteaRepoDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a repository by owner and name.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The repository ID.",
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"full_name": schema.StringAttribute{
				Computed:    true,
				Description: "The repository full name.",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "The repository description.",
			},
			"private": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the repository is private.",
			},
			"fork": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the repository is a fork.",
			},
			"mirror": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the repository is a mirror.",
			},
			"size": schema.Int64Attribute{
				Computed:    true,
				Description: "The repository size.",
			},
			"html_url": schema.StringAttribute{
				Computed:    true,
				Description: "The repository HTML URL.",
			},
			"ssh_url": schema.StringAttribute{
				Computed:    true,
				Description: "The repository SSH URL.",
			},
			"clone_url": schema.StringAttribute{
				Computed:    true,
				Description: "The repository clone URL.",
			},
			"website": schema.StringAttribute{
				Computed:    true,
				Description: "The repository website URL.",
			},
			"stars": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of stars on the repository.",
			},
			"forks": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of forks of the repository.",
			},
			"watchers": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of watchers on the repository.",
			},
			"open_issue_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of open issues in the repository.",
			},
			"default_branch": schema.StringAttribute{
				Computed:    true,
				Description: "The repository default branch.",
			},
			"created": schema.StringAttribute{
				Computed:    true,
				Description: "The creation timestamp.",
			},
			"updated": schema.StringAttribute{
				Computed:    true,
				Description: "The last update timestamp.",
			},
			"permission_admin": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the user has admin permissions on the repository.",
			},
			"permission_push": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the user has push permissions on the repository.",
			},
			"permission_pull": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the user has pull permissions on the repository.",
			},
			"default_merge_style": schema.StringAttribute{
				Computed:    true,
				Description: "The default merge style for pull requests in the repository.",
			},
		},
	}
}

func (d *GiteaRepoDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *GiteaRepoDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepoDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Username.ValueString() == "" {
		resp.Diagnostics.AddError("Failed to read repository", "name of repo owner must be passed")
		return
	}
	if data.Name.ValueString() == "" {
		resp.Diagnostics.AddError("Failed to read repository", "name of repo must be passed")
		return
	}

	username := strings.ToLower(data.Username.ValueString())
	name := strings.ToLower(data.Name.ValueString())

	repo, _, err := d.client.GetRepo(username, name)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository", err.Error())
		return
	}

	data.ID = types.StringValue(fmt.Sprintf("%d", repo.ID))
	data.Name = types.StringValue(repo.Name)
	data.Description = types.StringValue(repo.Description)
	data.FullName = types.StringValue(repo.FullName)
	data.Private = types.BoolValue(repo.Private)
	data.Fork = types.BoolValue(repo.Fork)
	data.Mirror = types.BoolValue(repo.Mirror)
	data.Size = types.Int64Value(int64(repo.Size))
	data.HTMLURL = types.StringValue(repo.HTMLURL)
	data.SSHURL = types.StringValue(repo.SSHURL)
	data.CloneURL = types.StringValue(repo.CloneURL)
	data.Website = types.StringValue(repo.Website)
	data.Stars = types.Int64Value(int64(repo.Stars))
	data.Forks = types.Int64Value(int64(repo.Forks))
	data.Watchers = types.Int64Value(int64(repo.Watchers))
	data.OpenIssueCount = types.Int64Value(int64(repo.OpenIssues))
	data.DefaultBranch = types.StringValue(repo.DefaultBranch)
	data.DefaultMergeStyle = types.StringValue(string(repo.DefaultMergeStyle))
	data.Created = types.StringValue(timeToString(repo.Created))
	data.Updated = types.StringValue(timeToString(repo.Updated))

	if repo.Permissions != nil {
		data.PermissionAdmin = types.BoolValue(repo.Permissions.Admin)
		data.PermissionPush = types.BoolValue(repo.Permissions.Push)
		data.PermissionPull = types.BoolValue(repo.Permissions.Pull)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
