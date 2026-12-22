package provider

import (
	"context"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaRepositoryFilesDataSource{}

func NewGiteaRepositoryFilesDataSource() datasource.DataSource {
	return &GiteaRepositoryFilesDataSource{}
}

type GiteaRepositoryFilesDataSource struct {
	client *gitea.Client
}

type GiteaRepositoryFilesDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	Branch          types.String `tfsdk:"branch"`
	Paths           types.List   `tfsdk:"paths"`
	Files           types.List   `tfsdk:"files"`
}

func (d *GiteaRepositoryFilesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_files"
}

func (d *GiteaRepositoryFilesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches multiple repository files in a single request.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The repository files resource ID.",
			},
			repositoryOwnerField: schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
			},
			repositoryNameField: schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"branch": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The branch or ref to read from.",
			},
			"paths": schema.ListAttribute{
				ElementType: types.StringType,
				Required:    true,
				Description: "The repository paths to fetch.",
			},
			"files": schema.ListAttribute{
				Computed:    true,
				Description: "The fetched file metadata and contents.",
				ElementType: contentModelType,
			},
		},
	}
}

func (d *GiteaRepositoryFilesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaRepositoryFilesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepositoryFilesDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	branch := data.Branch.ValueString()

	rawPaths := listToStringSlice(ctx, data.Paths)
	paths := make([]string, 0, len(rawPaths))
	for _, p := range rawPaths {
		paths = append(paths, strings.TrimPrefix(p, "/"))
	}

	files, _, err := d.client.PostRepoFileContents(owner, repo, branch, gitea.GetFilesOptions{Files: paths})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository files", err.Error())
		return
	}

	filesList, diags := contentsListValue(ctx, files)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildResourceID(owner, repo, branch, strings.Join(copyAndSortStrings(paths), "|")))
	data.Files = filesList

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
