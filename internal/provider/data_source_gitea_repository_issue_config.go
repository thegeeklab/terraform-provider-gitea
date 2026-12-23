package provider

import (
	"context"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaRepositoryIssueConfigDataSource{}

func NewGiteaRepositoryIssueConfigDataSource() datasource.DataSource {
	return &GiteaRepositoryIssueConfigDataSource{}
}

type GiteaRepositoryIssueConfigDataSource struct {
	client *gitea.Client
}

type GiteaRepositoryIssueConfigDataSourceModel struct {
	ID                 types.String `tfsdk:"id"`
	RepositoryOwner    types.String `tfsdk:"repository_owner"`
	Repository         types.String `tfsdk:"repository"`
	BlankIssuesEnabled types.Bool   `tfsdk:"blank_issues_enabled"`
	ContactLinks       types.List   `tfsdk:"contact_links"`
	Valid              types.Bool   `tfsdk:"valid"`
	ValidationMessage  types.String `tfsdk:"validation_message"`
}

func (d *GiteaRepositoryIssueConfigDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_issue_config"
}

func (d *GiteaRepositoryIssueConfigDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches the parsed issue configuration for a repository.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The repository issue config resource ID.",
			},
			repositoryOwnerField: schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
			},
			repositoryNameField: schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"blank_issues_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether blank issues are allowed.",
			},
			"contact_links": schema.ListAttribute{
				Computed:    true,
				Description: "The configured contact links.",
				ElementType: contactLinkModelType,
			},
			"valid": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the repository issue config validates.",
			},
			"validation_message": schema.StringAttribute{
				Computed:    true,
				Description: "The validation details returned by Gitea.",
			},
		},
	}
}

func (d *GiteaRepositoryIssueConfigDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaRepositoryIssueConfigDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepositoryIssueConfigDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())

	config, _, err := d.client.GetIssueConfig(owner, repo)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository issue config", err.Error())
		return
	}

	validation, _, err := d.client.ValidateIssueConfig(owner, repo)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository issue config", err.Error())
		return
	}

	contactLinks, diags := contactLinksListValue(ctx, config.ContactLinks)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildResourceID(owner, repo))
	data.BlankIssuesEnabled = types.BoolValue(config.BlankIssuesEnabled)
	data.ContactLinks = contactLinks
	data.Valid = types.BoolValue(validation.Valid)
	data.ValidationMessage = types.StringValue(validation.Message)

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
