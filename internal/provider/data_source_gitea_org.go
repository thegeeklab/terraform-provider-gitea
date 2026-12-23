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

var _ datasource.DataSource = &GiteaOrgDataSource{}

func NewGiteaOrgDataSource() datasource.DataSource {
	return &GiteaOrgDataSource{}
}

type GiteaOrgDataSource struct {
	client *gitea.Client
}

type GiteaOrgDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	FullName    types.String `tfsdk:"full_name"`
	Description types.String `tfsdk:"description"`
	AvatarURL   types.String `tfsdk:"avatar_url"`
	Website     types.String `tfsdk:"website"`
	Location    types.String `tfsdk:"location"`
	Visibility  types.String `tfsdk:"visibility"`
}

func (d *GiteaOrgDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_org"
}

func (d *GiteaOrgDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Gets a single organization.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The organization ID.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The name of the organization.",
			},
			"full_name": schema.StringAttribute{
				Computed:    true,
				Description: "The full name of the organization.",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "A description of this organization.",
			},
			"avatar_url": schema.StringAttribute{
				Computed:    true,
				Description: "The avatar URL.",
			},
			"website": schema.StringAttribute{
				Computed:    true,
				Description: "A link to a website with more information about this organization.",
			},
			"location": schema.StringAttribute{
				Computed:    true,
				Description: "The location of the organization.",
			},
			"visibility": schema.StringAttribute{
				Computed:    true,
				Description: "The visibility of the organization. Can be `public`, `limited` or `private`.",
			},
		},
	}
}

func (d *GiteaOrgDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *GiteaOrgDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaOrgDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Name.ValueString() == "" {
		resp.Diagnostics.AddError("Failed to read organization", "name of org must be passed")
		return
	}

	name := strings.ToLower(data.Name.ValueString())

	org, _, err := d.client.GetOrg(name)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read organization", err.Error())
		return
	}

	data.ID = types.StringValue(fmt.Sprintf("%d", org.ID))
	data.Name = types.StringValue(org.Name)
	data.FullName = types.StringValue(org.FullName)
	data.AvatarURL = types.StringValue(org.AvatarURL)
	data.Location = types.StringValue(org.Location)
	data.Website = types.StringValue(org.Website)
	data.Description = types.StringValue(org.Description)
	data.Visibility = types.StringValue(org.Visibility)

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
