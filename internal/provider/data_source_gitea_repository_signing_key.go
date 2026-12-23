package provider

import (
	"context"
	"net/http"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaRepositorySigningKeyDataSource{}

func NewGiteaRepositorySigningKeyDataSource() datasource.DataSource {
	return &GiteaRepositorySigningKeyDataSource{}
}

type GiteaRepositorySigningKeyDataSource struct {
	client *gitea.Client
}

type GiteaRepositorySigningKeyDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	GPGPublicKey    types.String `tfsdk:"gpg_public_key"`
	SSHPublicKey    types.String `tfsdk:"ssh_public_key"`
}

func (d *GiteaRepositorySigningKeyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_signing_key"
}

func (d *GiteaRepositorySigningKeyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches repository signing keys.",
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
			"gpg_public_key": schema.StringAttribute{
				Computed:    true,
				Description: "The repository GPG signing key, if available.",
			},
			"ssh_public_key": schema.StringAttribute{
				Computed:    true,
				Description: "The repository SSH signing key, if available.",
			},
		},
	}
}

func (d *GiteaRepositorySigningKeyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaRepositorySigningKeyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepositorySigningKeyDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())

	gpgKey, gpgResp, gpgErr := d.client.GetRepoSigningKeyGPG(owner, repo)
	if gpgErr != nil {
		if gpgResp == nil || gpgResp.StatusCode != http.StatusNotFound {
			resp.Diagnostics.AddError("Failed to read repository signing key", gpgErr.Error())
			return
		}
		gpgKey = ""
	}

	sshKey, sshResp, sshErr := d.client.GetRepoSigningKeySSH(owner, repo)
	if sshErr != nil {
		if sshResp == nil || sshResp.StatusCode != http.StatusNotFound {
			resp.Diagnostics.AddError("Failed to read repository signing key", sshErr.Error())
			return
		}
		sshKey = ""
	}

	data.ID = types.StringValue(buildResourceID(owner, repo))
	data.GPGPublicKey = types.StringValue(strings.TrimSpace(gpgKey))
	data.SSHPublicKey = types.StringValue(strings.TrimSpace(sshKey))

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
