package provider

import (
	"context"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaRepositorySubscribersDataSource{}

func NewGiteaRepositorySubscribersDataSource() datasource.DataSource {
	return &GiteaRepositorySubscribersDataSource{}
}

type GiteaRepositorySubscribersDataSource struct {
	client *gitea.Client
}

type GiteaRepositorySubscribersDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	Subscribers     types.List   `tfsdk:"subscribers"`
}

func (d *GiteaRepositorySubscribersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_subscribers"
}

func (d *GiteaRepositorySubscribersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists repository subscribers.",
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
			"subscribers": schema.ListAttribute{
				Computed:    true,
				Description: "The repository subscribers.",
				ElementType: userModelType,
			},
		},
	}
}

func (d *GiteaRepositorySubscribersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaRepositorySubscribersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepositorySubscribersDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())

	subscribers, err := collectPaginated(func(page int) ([]*gitea.User, error) {
		items, _, callErr := d.client.ListRepoSubscribers(owner, repo, gitea.ListOptions{Page: page, PageSize: 100})
		return items, callErr
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository subscribers", err.Error())
		return
	}

	subscribersList, diags := usersListValue(ctx, subscribers)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildResourceID(owner, repo))
	data.Subscribers = subscribersList

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
