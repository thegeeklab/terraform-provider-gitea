package provider

import (
	"context"
	"fmt"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaReposDataSource{}

func NewGiteaReposDataSource() datasource.DataSource {
	return &GiteaReposDataSource{}
}

type GiteaReposDataSource struct {
	client *gitea.Client
}

type GiteaReposDataSourceModel struct {
	ID           types.String `tfsdk:"id"`
	Username     types.String `tfsdk:"username"`
	Repositories types.List   `tfsdk:"repositories"`
}

func (d *GiteaReposDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repositories"
}

func (d *GiteaReposDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists repositories of a user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The repositories resource ID.",
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The owner whose repositories to list.",
			},
			"repositories": schema.ListAttribute{
				Computed:    true,
				Description: "The repositories returned for the user.",
				ElementType: types.ObjectType{
					AttrTypes: repositoryModelType.AttrTypes,
				},
			},
		},
	}
}

func (d *GiteaReposDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *GiteaReposDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaReposDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	username := data.Username.ValueString()

	repos, err := collectPaginated(func(page int) ([]*gitea.Repository, error) {
		items, _, err := d.client.ListUserRepos(username, gitea.ListReposOptions{
			ListOptions: gitea.ListOptions{Page: page, PageSize: 50},
		})
		return items, err
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repositories", fmt.Sprintf("unable to list repos for user %q: %s", username, err.Error()))
		return
	}

	result := make([]repositoryModel, 0, len(repos))
	for _, repo := range repos {
		if repo == nil {
			continue
		}

		result = append(result, repositoryModel{
			ID:            types.Int64Value(repo.ID),
			Name:          types.StringValue(repo.Name),
			FullName:      types.StringValue(repo.FullName),
			Description:   types.StringValue(repo.Description),
			Private:       types.BoolValue(repo.Private),
			Fork:          types.BoolValue(repo.Fork),
			Mirror:        types.BoolValue(repo.Mirror),
			Size:          types.Int64Value(int64(repo.Size)),
			HTMLURL:       types.StringValue(repo.HTMLURL),
			SSHURL:        types.StringValue(repo.SSHURL),
			CloneURL:      types.StringValue(repo.CloneURL),
			Website:       types.StringValue(repo.Website),
			Stars:         types.Int64Value(int64(repo.Stars)),
			Forks:         types.Int64Value(int64(repo.Forks)),
			Watchers:      types.Int64Value(int64(repo.Watchers)),
			OpenIssues:    types.Int64Value(int64(repo.OpenIssues)),
			DefaultBranch: types.StringValue(repo.DefaultBranch),
			Archived:      types.BoolValue(repo.Archived),
			Created:       types.StringValue(timeToString(repo.Created)),
			Updated:       types.StringValue(timeToString(repo.Updated)),
		})
	}

	repositories, diags := types.ListValueFrom(ctx, repositoryModelType, result)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(fmt.Sprintf("user:%s:repos", username))
	data.Repositories = repositories

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
