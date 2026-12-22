package provider

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
)

// Ensure GiteaProvider satisfies various provider interfaces.
var _ provider.Provider = &GiteaProvider{}

// GiteaProvider defines the provider implementation.
type GiteaProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// GiteaProviderModel describes the provider configuration.
type GiteaProviderModel struct {
	Token      types.String `tfsdk:"token"`
	Username   types.String `tfsdk:"username"`
	Password   types.String `tfsdk:"password"`
	BaseURL    types.String `tfsdk:"base_url"`
	CACertFile types.String `tfsdk:"cacert_file"`
	Insecure   types.Bool   `tfsdk:"insecure"`
}

func (p *GiteaProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "gitea"
	resp.Version = p.version
}

func (p *GiteaProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The application token used to connect to Gitea.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("username")),
					stringvalidator.ConflictsWith(path.MatchRoot("password")),
				},
			},
			"username": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The username used for basic authentication.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("token")),
				},
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The password used for basic authentication.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("token")),
				},
			},
			"base_url": schema.StringAttribute{
				Optional:    true,
				Description: "The Gitea base API URL.",
				Validators: []validator.String{
					validateAPIURLVersion{},
				},
			},
			"cacert_file": schema.StringAttribute{
				Optional:    true,
				Description: "A file containing the CA certificate to use when the SSL certificate is not from a standard chain.",
			},
			"insecure": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to disable SSL verification of API calls.",
			},
		},
	}
}

func (p *GiteaProvider) Configure(
	ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse,
) {
	var data GiteaProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	config := Config{
		Token:      envOrValue(data.Token, "GITEA_TOKEN"),
		Username:   envOrValue(data.Username, "GITEA_USERNAME"),
		Password:   envOrValue(data.Password, "GITEA_PASSWORD"),
		BaseURL:    envOrValue(data.BaseURL, "GITEA_BASE_URL"),
		CACertFile: data.CACertFile.ValueString(),
		Insecure:   data.Insecure.ValueBool(),
	}

	// Enforce the token vs basic auth exclusivity for values injected via the
	// environment, since schema-level validators only see configured values.
	if config.Token != "" && (config.Username != "" || config.Password != "") {
		resp.Diagnostics.AddError(
			"Conflicting provider configuration",
			"`token` and `username`/`password` are mutually exclusive. "+
				"Configure either token authentication or basic authentication, not both.",
		)

		return
	}

	client, err := config.Client()
	if err != nil {
		resp.Diagnostics.AddError(
			"Failed to configure the Gitea client",
			err.Error(),
		)

		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *GiteaProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewGiteaOrgResource,
		NewGiteaUserResource,
		NewGiteaOauthAppResource,
		NewGiteaRepositoryResource,
		NewGiteaForkResource,
		NewGiteaPublicKeyResource,
		NewGiteaGPGKeyResource,
		NewGiteaTeamResource,
		NewGiteaTeamMembershipResource,
		NewGiteaTeamMembersResource,
		NewGiteaGitHookResource,
		NewGiteaTokenResource,
		NewGiteaRepositoryKeyResource,
		NewGiteaRepositoryWebhookResource,
		NewGiteaRepositoryBranchProtectionResource,
		NewGiteaRepositoryActionsVariableResource,
		NewGiteaRepositoryActionsSecretResource,
		NewGiteaRepositoryBranchResource,
		NewGiteaRepositoryFileResource,
		NewGiteaRepositoryCollaboratorResource,
		NewGiteaOrgActionsVariableResource,
		NewGiteaOrgActionsSecretResource,
		NewGiteaUserActionsVariableResource,
		NewGiteaUserActionsSecretResource,
		NewGiteaIssueAttachmentResource,
		NewGiteaIssueCommentAttachmentResource,
		NewGiteaRepositoryActionsWorkflowStateResource,
	}
}

func (p *GiteaProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewGiteaUserDataSource,
		NewGiteaOrgDataSource,
		NewGiteaTeamDataSource,
		NewGiteaTeamsDataSource,
		NewGiteaTeamMembersDataSource,
		NewGiteaRepoDataSource,
		NewGiteaRepositoryFileDataSource,
		NewGiteaRepositoryFilesDataSource,
		NewGiteaPackageVersionsDataSource,
		NewGiteaRepositoryIssueConfigDataSource,
		NewGiteaRepositoryLicensesDataSource,
		NewGiteaRepositorySigningKeyDataSource,
		NewGiteaRepositorySubscribersDataSource,
		NewGiteaTeamRepositoryDataSource,
		NewGiteaPullRequestByBaseHeadDataSource,
		NewGiteaRepositoryActionsWorkflowsDataSource,
		NewGiteaRepositoryActionsArtifactsDataSource,
		NewGiteaIssueAttachmentsDataSource,
		NewGiteaIssueCommentAttachmentsDataSource,
		NewGiteaActionsRunnersDataSource,
		NewGiteaActionsRunsDataSource,
		NewGiteaActionsJobsDataSource,
		NewGiteaActionsRunnerRegistrationTokenDataSource,
		NewGiteaRepositoryActionsArtifactDataSource,
		NewGiteaRepositoryWebhookDataSource,
		NewGiteaReposDataSource,
	}
}

// New returns a function that instantiates the provider for the framework server.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &GiteaProvider{
			version: version,
		}
	}
}

func envOrValue(v types.String, env string) string {
	if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		return v.ValueString()
	}

	return os.Getenv(env)
}

// validateAPIURLVersion rejects base URLs that already contain the API path and
// RFC 2606 violating localhost subdomains.
type validateAPIURLVersion struct{}

func (v validateAPIURLVersion) Description(_ context.Context) string {
	return "base URL must not include the /api/v1 path and must not use a subdomain of localhost"
}

func (v validateAPIURLVersion) MarkdownDescription(_ context.Context) string {
	return "base URL must not include the `/api/v1` path and must not use a subdomain of `localhost`"
}

func (v validateAPIURLVersion) ValidateString(
	_ context.Context, req validator.StringRequest, resp *validator.StringResponse,
) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()

	if strings.HasSuffix(value, "/api/v1") || strings.HasSuffix(value, "/api/v1/") {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid base URL",
			fmt.Sprintf("base URL format is incorrect; please leave out the API path: %s", value),
		)
	}

	if strings.Contains(value, "localhost") && strings.Contains(value, ".") {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid base URL",
			"base URL violates RFC 2606; please do not define a subdomain for localhost",
		)
	}
}
