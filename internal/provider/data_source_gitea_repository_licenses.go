package provider

import (
	"context"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaRepositoryLicensesDataSource{}

func NewGiteaRepositoryLicensesDataSource() datasource.DataSource {
	return &GiteaRepositoryLicensesDataSource{}
}

type GiteaRepositoryLicensesDataSource struct {
	client *gitea.Client
}

type GiteaRepositoryLicensesDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	Licenses        types.List   `tfsdk:"licenses"`
}

func (d *GiteaRepositoryLicensesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_licenses"
}

func (d *GiteaRepositoryLicensesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists detected licenses for a repository.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
			},
			repositoryOwnerField: schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
			},
			repositoryNameField: schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"licenses": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "Detected repository licenses.",
			},
		},
	}
}

func (d *GiteaRepositoryLicensesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaRepositoryLicensesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepositoryLicensesDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())

	licenses, _, err := d.client.GetRepoLicenses(owner, repo)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository licenses", err.Error())
		return
	}

	data.ID = types.StringValue(buildResourceID(owner, repo))
	data.Licenses = stringSliceToListValue(ctx, copyAndSortStrings(licenses))

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
