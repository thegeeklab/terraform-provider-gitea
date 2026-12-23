package provider

import (
	"context"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaPullRequestByBaseHeadDataSource{}

func NewGiteaPullRequestByBaseHeadDataSource() datasource.DataSource {
	return &GiteaPullRequestByBaseHeadDataSource{}
}

type GiteaPullRequestByBaseHeadDataSource struct {
	client *gitea.Client
}

type GiteaPullRequestByBaseHeadDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	BaseRef         types.String `tfsdk:"base_ref"`
	HeadRef         types.String `tfsdk:"head_ref"`
	PullRequest     types.List   `tfsdk:"pull_request"`
}

func (d *GiteaPullRequestByBaseHeadDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_pull_request_by_base_head"
}

func (d *GiteaPullRequestByBaseHeadDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a pull request by base and head branch names.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The pull request resource ID.",
			},
			repositoryOwnerField: schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
			},
			repositoryNameField: schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"base_ref": schema.StringAttribute{
				Required:    true,
				Description: "The base branch name.",
			},
			"head_ref": schema.StringAttribute{
				Required:    true,
				Description: "The head branch name.",
			},
			"pull_request": schema.ListAttribute{
				Computed:    true,
				Description: "The matching pull request.",
				ElementType: pullRequestModelType,
			},
		},
	}
}

func (d *GiteaPullRequestByBaseHeadDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaPullRequestByBaseHeadDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaPullRequestByBaseHeadDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	baseRef := data.BaseRef.ValueString()
	headRef := data.HeadRef.ValueString()

	pr, _, err := d.client.GetPullRequestByBaseHead(owner, repo, baseRef, headRef)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read pull request", err.Error())
		return
	}

	pullRequest, diags := types.ListValueFrom(ctx, pullRequestModelType, []pullRequestModel{flattenPullRequest(pr)})
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildResourceID(owner, repo, baseRef, headRef))
	data.PullRequest = pullRequest

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
