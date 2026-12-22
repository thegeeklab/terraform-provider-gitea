package provider

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func repositoryIdentityDataSourceAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		repositoryOwnerField: schema.StringAttribute{
			Required:    true,
			Description: "The repository owner.",
		},
		repositoryNameField: schema.StringAttribute{
			Required:    true,
			Description: "The repository name.",
		},
	}
}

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
				Computed: true,
			},
			repositoryOwnerField: schema.StringAttribute{
				Required: true,
			},
			repositoryNameField: schema.StringAttribute{
				Required: true,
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
				Computed: true,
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
				Description: "All discovered versions for the package.",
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
				Computed: true,
			},
			repositoryOwnerField: schema.StringAttribute{
				Required: true,
			},
			repositoryNameField: schema.StringAttribute{
				Required: true,
			},
			"blank_issues_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether blank issues are allowed.",
			},
			"contact_links": schema.ListAttribute{
				Computed:    true,
				Description: "Configured contact links.",
				ElementType: contactLinkModelType,
			},
			"valid": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the repository issue config validates.",
			},
			"validation_message": schema.StringAttribute{
				Computed:    true,
				Description: "Validation details returned by Gitea.",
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
				Computed: true,
			},
			repositoryOwnerField: schema.StringAttribute{
				Required: true,
			},
			repositoryNameField: schema.StringAttribute{
				Required: true,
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
				Computed: true,
			},
			repositoryOwnerField: schema.StringAttribute{
				Required: true,
			},
			repositoryNameField: schema.StringAttribute{
				Required: true,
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
	if gpgErr != nil && (gpgResp == nil || gpgResp.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Failed to read repository signing key", gpgErr.Error())
		return
	}

	sshKey, sshResp, sshErr := d.client.GetRepoSigningKeySSH(owner, repo)
	if sshErr != nil && (sshResp == nil || sshResp.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Failed to read repository signing key", sshErr.Error())
		return
	}

	data.ID = types.StringValue(buildResourceID(owner, repo))
	data.GPGPublicKey = types.StringValue(strings.TrimSpace(gpgKey))
	data.SSHPublicKey = types.StringValue(strings.TrimSpace(sshKey))

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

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
				Computed: true,
			},
			repositoryOwnerField: schema.StringAttribute{
				Required: true,
			},
			repositoryNameField: schema.StringAttribute{
				Required: true,
			},
			"subscribers": schema.ListAttribute{
				Computed:    true,
				Description: "Repository subscribers.",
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

var _ datasource.DataSource = &GiteaTeamRepositoryDataSource{}

func NewGiteaTeamRepositoryDataSource() datasource.DataSource {
	return &GiteaTeamRepositoryDataSource{}
}

type GiteaTeamRepositoryDataSource struct {
	client *gitea.Client
}

type GiteaTeamRepositoryDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	TeamID          types.Int64  `tfsdk:"team_id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	FullName        types.String `tfsdk:"full_name"`
	Private         types.Bool   `tfsdk:"private"`
	HTMLURL         types.String `tfsdk:"html_url"`
	DefaultBranch   types.String `tfsdk:"default_branch"`
}

func (d *GiteaTeamRepositoryDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_repository"
}

func (d *GiteaTeamRepositoryDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Gets a repository attached to a team.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"team_id": schema.Int64Attribute{
				Required:    true,
				Description: "The team ID.",
			},
			repositoryOwnerField: schema.StringAttribute{
				Required: true,
			},
			repositoryNameField: schema.StringAttribute{
				Required: true,
			},
			"full_name": schema.StringAttribute{
				Computed: true,
			},
			"private": schema.BoolAttribute{
				Computed: true,
			},
			"html_url": schema.StringAttribute{
				Computed: true,
			},
			"default_branch": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

func (d *GiteaTeamRepositoryDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaTeamRepositoryDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaTeamRepositoryDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	teamID := data.TeamID.ValueInt64()
	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repoName := strings.ToLower(data.Repository.ValueString())

	repo, respGet, err := d.client.GetTeamRepository(teamID, owner, repoName)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.Diagnostics.AddError("Failed to read team repository", fmt.Sprintf("repository %s/%s is not attached to team %d", owner, repoName, teamID))
			return
		}
		resp.Diagnostics.AddError("Failed to read team repository", err.Error())
		return
	}

	data.ID = types.StringValue(fmt.Sprintf("%d", repo.ID))
	data.FullName = types.StringValue(repo.FullName)
	data.Private = types.BoolValue(repo.Private)
	data.HTMLURL = types.StringValue(repo.HTMLURL)
	data.DefaultBranch = types.StringValue(repo.DefaultBranch)

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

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
				Computed: true,
			},
			repositoryOwnerField: schema.StringAttribute{
				Required: true,
			},
			repositoryNameField: schema.StringAttribute{
				Required: true,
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
