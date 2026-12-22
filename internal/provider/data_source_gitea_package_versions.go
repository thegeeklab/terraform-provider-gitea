package provider

import (
	"context"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaPackageVersionsDataSource{}

func NewGiteaPackageVersionsDataSource() datasource.DataSource {
	return &GiteaPackageVersionsDataSource{}
}

type GiteaPackageVersionsDataSource struct {
	client *gitea.Client
}

type GiteaPackageVersionsDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	Owner       types.String `tfsdk:"owner"`
	PackageType types.String `tfsdk:"package_type"`
	Name        types.String `tfsdk:"name"`
	Versions    types.List   `tfsdk:"versions"`
}

func (d *GiteaPackageVersionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_package_versions"
}

func (d *GiteaPackageVersionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all versions of a package.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The package versions resource ID.",
			},
			"owner": schema.StringAttribute{
				Required:    true,
				Description: "The package owner.",
			},
			"package_type": schema.StringAttribute{
				Required:    true,
				Description: "The package type.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The package name.",
			},
			"versions": schema.ListAttribute{
				Computed:    true,
				Description: "The discovered package versions.",
				ElementType: packageVersionModelType,
			},
		},
	}
}

func (d *GiteaPackageVersionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaPackageVersionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaPackageVersionsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := data.Owner.ValueString()
	packageType := data.PackageType.ValueString()
	name := data.Name.ValueString()

	packages, err := collectPaginated(func(page int) ([]*gitea.Package, error) {
		items, _, callErr := d.client.ListPackageVersions(owner, packageType, name, gitea.ListPackagesOptions{
			ListOptions: gitea.ListOptions{Page: page, PageSize: 100},
		})
		return items, callErr
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read package versions", err.Error())
		return
	}

	versions, diags := packageVersionsListValue(ctx, packages)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildResourceID(owner, packageType, name))
	data.Versions = versions

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
