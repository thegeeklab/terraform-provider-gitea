package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                 = &GiteaRepositoryResource{}
	_ resource.ResourceWithConfigure    = &GiteaRepositoryResource{}
	_ resource.ResourceWithImportState  = &GiteaRepositoryResource{}
	_ resource.ResourceWithUpgradeState = &GiteaRepositoryResource{}
)

func NewGiteaRepositoryResource() resource.Resource {
	return &GiteaRepositoryResource{}
}

type GiteaRepositoryResource struct {
	client *gitea.Client
}

type GiteaRepositoryResourceModel struct {
	ID                           types.String `tfsdk:"id"`
	Username                     types.String `tfsdk:"username"`
	Name                         types.String `tfsdk:"name"`
	AutoInit                     types.Bool   `tfsdk:"auto_init"`
	RepoTemplate                 types.Bool   `tfsdk:"repo_template"`
	IssueLabels                  types.String `tfsdk:"issue_labels"`
	Gitignores                   types.String `tfsdk:"gitignores"`
	License                      types.String `tfsdk:"license"`
	Readme                       types.String `tfsdk:"readme"`
	Description                  types.String `tfsdk:"description"`
	Private                      types.Bool   `tfsdk:"private"`
	DefaultBranch                types.String `tfsdk:"default_branch"`
	Created                      types.String `tfsdk:"created"`
	Updated                      types.String `tfsdk:"updated"`
	PermissionAdmin              types.Bool   `tfsdk:"permission_admin"`
	PermissionPush               types.Bool   `tfsdk:"permission_push"`
	PermissionPull               types.Bool   `tfsdk:"permission_pull"`
	Website                      types.String `tfsdk:"website"`
	HasIssues                    types.Bool   `tfsdk:"has_issues"`
	HasWiki                      types.Bool   `tfsdk:"has_wiki"`
	HasPullRequests              types.Bool   `tfsdk:"has_pull_requests"`
	HasProjects                  types.Bool   `tfsdk:"has_projects"`
	IgnoreWhitespaceConflicts    types.Bool   `tfsdk:"ignore_whitespace_conflicts"`
	AllowMerge                   types.Bool   `tfsdk:"allow_merge_commits"`
	AllowRebase                  types.Bool   `tfsdk:"allow_rebase"`
	AllowRebaseMerge             types.Bool   `tfsdk:"allow_rebase_explicit"`
	AllowSquash                  types.Bool   `tfsdk:"allow_squash_merge"`
	Archived                     types.Bool   `tfsdk:"archived"`
	ArchiveOnDestroy             types.Bool   `tfsdk:"archive_on_destroy"`
	AllowManualMerge             types.Bool   `tfsdk:"allow_manual_merge"`
	AutodetectManualMerge        types.Bool   `tfsdk:"autodetect_manual_merge"`
	Mirror                       types.Bool   `tfsdk:"mirror"`
	MigrationCloneAddress        types.String `tfsdk:"migration_clone_address"`
	MigrationService             types.String `tfsdk:"migration_service"`
	MigrationServiceAuthName     types.String `tfsdk:"migration_service_auth_username"`
	MigrationServiceAuthPassword types.String `tfsdk:"migration_service_auth_password"`
	MigrationServiceAuthToken    types.String `tfsdk:"migration_service_auth_token"`
	MigrationMilestones          types.Bool   `tfsdk:"migration_milestones"`
	MigrationReleases            types.Bool   `tfsdk:"migration_releases"`
	MigrationIssueLabels         types.Bool   `tfsdk:"migration_issue_labels"`
	MigrationMirrorInterval      types.String `tfsdk:"migration_mirror_interval"`
	MigrationLFS                 types.Bool   `tfsdk:"migration_lfs"`
	MigrationLFSEndpoint         types.String `tfsdk:"migration_lfs_endpoint"`
	CloneURL                     types.String `tfsdk:"clone_url"`
	HTMLURL                      types.String `tfsdk:"html_url"`
	SSHURL                       types.String `tfsdk:"ssh_url"`
	SourceTemplate               types.String `tfsdk:"source_template"`
	SourceTemplateItems          types.List   `tfsdk:"source_template_items"`
	DefaultMergeStyle            types.String `tfsdk:"default_merge_style"`
}

// GiteaRepositoryResourceModelV1 represents the resource state at schema
// versions 0 and 1, which additionally contained the deprecated
// `migration_clone_addresse` typo attribute.
type GiteaRepositoryResourceModelV1 struct {
	GiteaRepositoryResourceModel
	MigrationCloneAddresse types.String `tfsdk:"migration_clone_addresse"`
}

func (r *GiteaRepositoryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository"
}

func (r *GiteaRepositoryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = repositoryResourceSchema()
}

func repositoryResourceSchema() schema.Schema {
	return schema.Schema{
		Version: 2,
		Description: "`gitea_repository` manages a Gitea repository.\n\n" +
			"Per default this repository will be initialized with the provided configuration (gitignore, license etc.).\n" +
			"If the `username` property is set to an organization name, the provider will try to look if this organization exists " +
			"and create the repository under the organization scope.\n\n" +
			"Repository migrations have some properties that are not available to regular repositories. These are all prefixed with `migration_`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The repository ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"auto_init": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the repository should be initiated with the configured values.",
			},
			"repo_template": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether the repository is a template repository.",
			},
			"issue_labels": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("Default"),
				Description: "The issue label configuration to be used in this repository.\n" +
					"Need to exist in the Gitea instance.",
			},
			"gitignores": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(""),
				Description: "A specific gitignore that should be committed to the repository " +
					"on creation if `auto_init` is set to `true`\n" +
					"Need to exist in the Gitea instance.",
			},
			"license": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(""),
				Description: "The license under which the source code of this repository should be.\n" +
					"Need to exist in the Gitea instance.",
			},
			"readme": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(""),
				Description: "A specific README template that should be committed to the repository " +
					"on creation if `auto_init` is set to `true`\n" +
					"Need to exist in the Gitea instance.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "The description of the repository.",
			},
			"private": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the repository is private.",
			},
			"default_branch": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("main"),
				Description: "The default branch of the repository. Defaults to `main`.",
			},
			"created": schema.StringAttribute{
				Computed:    true,
				Description: "The creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated": schema.StringAttribute{
				Computed:    true,
				Description: "The last update timestamp.",
			},
			"permission_admin": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the user has admin permissions.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"permission_push": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the user has push permissions.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"permission_pull": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the user has pull permissions.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"website": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "A link to a website with more information.",
			},
			"has_issues": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the repository has issue management enabled.",
			},
			"has_wiki": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the repository has the native wiki enabled.",
			},
			"has_pull_requests": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the repository accepts pull requests.",
			},
			"has_projects": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the repository has the native project management enabled.",
			},
			"ignore_whitespace_conflicts": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether to ignore whitespace conflicts when merging pull requests.",
			},
			"allow_merge_commits": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether merge commits are allowed.",
			},
			"allow_rebase": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether rebase merges are allowed.",
			},
			"allow_rebase_explicit": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether rebase merges with an explicit merge commit are allowed.",
			},
			"allow_squash_merge": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether squash merges are allowed.",
			},
			"archived": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether the repository is archived.",
			},
			"archive_on_destroy": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether to archive the repository instead of deleting it on destroy.",
			},
			"allow_manual_merge": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether manually-merged pull requests are allowed.",
			},
			"autodetect_manual_merge": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether manually-merged pull requests are automatically detected.",
			},
			"mirror": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether the repository is a mirror.",
			},
			"migration_clone_address": schema.StringAttribute{
				Optional:    true,
				Description: "The address of the repository to migrate from.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"migration_service": schema.StringAttribute{
				Optional:    true,
				Description: "The migration service to use, e.g. `git`, `github`, `gitlab`, `gitea`, `gogs`, `onedev`, `gitbucket`, `codebase`, or `codecommit`. The supported values depend on the Gitea server version.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"migration_service_auth_username": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "The username for authenticating to the migration source.",
			},
			"migration_service_auth_password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				WriteOnly:   true,
				Description: "The password for authenticating to the migration source.",
			},
			"migration_service_auth_token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				WriteOnly:   true,
				Description: "The token for authenticating to the migration source.",
			},
			"migration_milestones": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether to migrate milestones.",
			},
			"migration_releases": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether to migrate releases.",
			},
			"migration_issue_labels": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether to migrate issue labels.",
			},
			"migration_mirror_interval": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("8h0m0s"),
				Description: "Valid time units are `h`, `m`, `s`. `0` to disable automatic sync.",
			},
			"migration_lfs": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to migrate Git LFS objects.",
			},
			"migration_lfs_endpoint": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "The endpoint for Git LFS objects during migration.",
			},
			"clone_url": schema.StringAttribute{
				Computed:    true,
				Description: "The repository clone URL.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"html_url": schema.StringAttribute{
				Computed:    true,
				Description: "The repository HTML URL.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ssh_url": schema.StringAttribute{
				Computed:    true,
				Description: "The repository SSH URL.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"source_template": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the template repository in the format `<owner>/<repository_name>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"source_template_items": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "The list of items that will be used from the template. " +
					"Possible values are `gitcontent`, `githooks`, `webhooks`, `topics`, `avatar`, `labels`.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				Validators: []validator.List{
					listvalidator.ValueStringsAre(
						stringvalidator.OneOf("gitcontent", "githooks", "webhooks", "topics", "avatar", "labels"),
					),
				},
			},
			"default_merge_style": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The default merge style for pull requests in this repository. Possible values are `merge`, `rebase`, `rebase-merge`, `squash`, `fast-forward-only`, or `manually-merged`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(gitea.MergeStyleMerge),
						string(gitea.MergeStyleRebase),
						string(gitea.MergeStyleRebaseMerge),
						string(gitea.MergeStyleSquash),
						string(gitea.MergeStyleFastForwardOnly),
						string(gitea.MergeStyleManuallyMerged),
					),
				},
			},
		},
	}
}

// repositoryResourceSchemaV1 returns the schema used by state version 1, which
// still contained the deprecated `migration_clone_addresse` typo attribute. It
// is reused as the prior schema for both the version 0 and version 1 state
// upgraders, as both prior states carry the same attribute set.
func repositoryResourceSchemaV1() schema.Schema {
	s := repositoryResourceSchema()
	s.Attributes["migration_clone_addresse"] = schema.StringAttribute{
		Optional:    true,
		Description: "Deprecated. Use `migration_clone_address` instead.",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}

	return s
}

func (r *GiteaRepositoryResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	priorSchema := repositoryResourceSchemaV1()

	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &priorSchema,
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var data GiteaRepositoryResourceModelV1

				resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
				if resp.Diagnostics.HasError() {
					return
				}

				data.Created = normalizeLegacyTimestamp(data.Created)
				data.Updated = normalizeLegacyTimestamp(data.Updated)
				data.MigrationServiceAuthPassword = types.StringNull()
				data.MigrationServiceAuthToken = types.StringNull()

				if data.AutoInit.IsNull() {
					data.AutoInit = types.BoolValue(true)
				}
				if data.RepoTemplate.IsNull() {
					data.RepoTemplate = types.BoolValue(false)
				}
				if data.IssueLabels.IsNull() {
					data.IssueLabels = types.StringValue("Default")
				}
				if data.Gitignores.IsNull() {
					data.Gitignores = types.StringValue("")
				}
				if data.License.IsNull() {
					data.License = types.StringValue("")
				}
				if data.Readme.IsNull() {
					data.Readme = types.StringValue("")
				}
				if data.Description.IsNull() {
					data.Description = types.StringValue("")
				}
				if data.Private.IsNull() {
					data.Private = types.BoolValue(true)
				}
				if data.DefaultBranch.IsNull() {
					data.DefaultBranch = types.StringValue("main")
				}
				if data.Website.IsNull() {
					data.Website = types.StringValue("")
				}
				if data.HasIssues.IsNull() {
					data.HasIssues = types.BoolValue(true)
				}
				if data.HasWiki.IsNull() {
					data.HasWiki = types.BoolValue(true)
				}
				if data.HasPullRequests.IsNull() {
					data.HasPullRequests = types.BoolValue(true)
				}
				if data.HasProjects.IsNull() {
					data.HasProjects = types.BoolValue(true)
				}
				if data.IgnoreWhitespaceConflicts.IsNull() {
					data.IgnoreWhitespaceConflicts = types.BoolValue(true)
				}
				if data.AllowMerge.IsNull() {
					data.AllowMerge = types.BoolValue(true)
				}
				if data.AllowRebase.IsNull() {
					data.AllowRebase = types.BoolValue(true)
				}
				if data.AllowRebaseMerge.IsNull() {
					data.AllowRebaseMerge = types.BoolValue(true)
				}
				if data.AllowSquash.IsNull() {
					data.AllowSquash = types.BoolValue(true)
				}
				if data.Archived.IsNull() {
					data.Archived = types.BoolValue(false)
				}
				if data.ArchiveOnDestroy.IsNull() {
					data.ArchiveOnDestroy = types.BoolValue(false)
				}
				if data.AllowManualMerge.IsNull() {
					data.AllowManualMerge = types.BoolValue(true)
				}
				if data.AutodetectManualMerge.IsNull() {
					data.AutodetectManualMerge = types.BoolValue(true)
				}
				if data.Mirror.IsNull() {
					data.Mirror = types.BoolValue(false)
				}
				if data.MigrationMilestones.IsNull() {
					data.MigrationMilestones = types.BoolValue(true)
				}
				if data.MigrationReleases.IsNull() {
					data.MigrationReleases = types.BoolValue(true)
				}
				if data.MigrationIssueLabels.IsNull() {
					data.MigrationIssueLabels = types.BoolValue(true)
				}
				if data.MigrationMirrorInterval.IsNull() {
					data.MigrationMirrorInterval = types.StringValue("8h0m0s")
				}
				if data.MigrationServiceAuthName.IsNull() {
					data.MigrationServiceAuthName = types.StringValue("")
				}
				if data.MigrationLFSEndpoint.IsNull() {
					data.MigrationLFSEndpoint = types.StringValue("")
				}

				data.MigrationCloneAddress = migrateLegacyMigrationCloneAddresseValue(data.MigrationCloneAddresse, data.MigrationCloneAddress)

				resp.Diagnostics.Append(resp.State.Set(ctx, data.GiteaRepositoryResourceModel)...)
			},
		},
		1: {
			PriorSchema: &priorSchema,
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var data GiteaRepositoryResourceModelV1

				resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
				if resp.Diagnostics.HasError() {
					return
				}

				data.MigrationCloneAddress = migrateLegacyMigrationCloneAddresseValue(data.MigrationCloneAddresse, data.MigrationCloneAddress)

				resp.Diagnostics.Append(resp.State.Set(ctx, data.GiteaRepositoryResourceModel)...)
			},
		},
	}
}

func migrateLegacyMigrationCloneAddresseValue(legacyCloneAddresse, cloneAddress types.String) types.String {
	if legacyCloneAddresse.IsNull() || legacyCloneAddresse.ValueString() == "" {
		return cloneAddress
	}

	if cloneAddress.IsNull() || cloneAddress.ValueString() == "" {
		return legacyCloneAddresse
	}

	return cloneAddress
}

func normalizeLegacyTimestamp(value types.String) types.String {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return value
	}

	if _, err := time.Parse(time.RFC3339, value.ValueString()); err == nil {
		return value
	}

	if parsed, err := time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", value.ValueString()); err == nil {
		if parsed.IsZero() {
			return types.StringValue("")
		}

		return types.StringValue(parsed.Format(time.RFC3339))
	}

	return value
}

func (r *GiteaRepositoryResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*gitea.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *gitea.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *GiteaRepositoryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data, configData GiteaRepositoryResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &configData)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Write-only attributes are not stored in plans or state, so read their
	// configured values directly from the configuration.
	data.MigrationServiceAuthPassword = configData.MigrationServiceAuthPassword
	data.MigrationServiceAuthToken = configData.MigrationServiceAuthToken

	repo, err := r.createRepository(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create repository", err.Error())
		return
	}

	setRepoResourceData(repo, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaRepositoryResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse repository ID", err.Error())
		return
	}

	repo, respGet, err := r.client.GetRepoByID(id)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read repository", err.Error())
		return
	}

	setRepoResourceData(repo, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, stateData GiteaRepositoryResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &stateData)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := gitea.EditRepoOption{
		Name:                      strPtr(data.Name.ValueString()),
		Description:               strPtr(data.Description.ValueString()),
		Website:                   strPtr(data.Website.ValueString()),
		Private:                   boolPtr(data.Private.ValueBool()),
		Template:                  boolPtr(data.RepoTemplate.ValueBool()),
		HasIssues:                 boolPtr(data.HasIssues.ValueBool()),
		HasWiki:                   boolPtr(data.HasWiki.ValueBool()),
		DefaultBranch:             strPtr(data.DefaultBranch.ValueString()),
		HasPullRequests:           boolPtr(data.HasPullRequests.ValueBool()),
		HasProjects:               boolPtr(data.HasProjects.ValueBool()),
		IgnoreWhitespaceConflicts: boolPtr(data.IgnoreWhitespaceConflicts.ValueBool()),
		AllowMerge:                boolPtr(data.AllowMerge.ValueBool()),
		AllowRebase:               boolPtr(data.AllowRebase.ValueBool()),
		AllowRebaseMerge:          boolPtr(data.AllowRebaseMerge.ValueBool()),
		AllowSquash:               boolPtr(data.AllowSquash.ValueBool()),
		AllowManualMerge:          boolPtr(data.AllowManualMerge.ValueBool()),
		AutodetectManualMerge:     boolPtr(data.AutodetectManualMerge.ValueBool()),
	}

	if v := data.DefaultMergeStyle.ValueString(); v != "" {
		mergeStyle := gitea.MergeStyle(v)
		opts.DefaultMergeStyle = &mergeStyle
	}

	if data.Mirror.ValueBool() {
		opts.MirrorInterval = strPtr(data.MigrationMirrorInterval.ValueString())
	} else {
		opts.Archived = boolPtr(data.Archived.ValueBool())
	}

	currentRepoName := data.Name.ValueString()
	if stateData.Name.ValueString() != data.Name.ValueString() {
		currentRepoName = stateData.Name.ValueString()
	}

	repo, _, err := r.client.EditRepo(data.Username.ValueString(), currentRepoName, opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update repository", err.Error())
		return
	}

	setRepoResourceData(repo, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaRepositoryResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := data.Username.ValueString()
	name := data.Name.ValueString()

	if data.ArchiveOnDestroy.ValueBool() {
		if data.Archived.ValueBool() {
			return
		}

		if err := r.archiveRepository(&data); err != nil {
			resp.Diagnostics.AddError("Failed to archive repository", err.Error())
		}

		return
	}

	if _, err := r.client.DeleteRepo(owner, name); err != nil {
		resp.Diagnostics.AddError("Failed to delete repository", err.Error())
	}
}

func (r *GiteaRepositoryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *GiteaRepositoryResource) createRepository(ctx context.Context, data *GiteaRepositoryResourceModel) (*gitea.Repository, error) {
	var orgRepo, hasAdmin bool

	_, respGet, err := r.client.GetOrg(data.Username.ValueString())
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			_, err := searchUserByName(r.client, data.Username.ValueString())
			if err != nil {
				if strings.Contains(err.Error(), "could not be found") {
					return nil, fmt.Errorf("creation of repository could not proceed as owner %s is not present in gitea", data.Username.ValueString())
				}
				hasAdmin = false
			} else {
				hasAdmin = true
			}
			orgRepo = false
		} else {
			return nil, err
		}
	} else {
		orgRepo = true
	}

	if cloneAddr := data.MigrationCloneAddress.ValueString(); cloneAddr != "" {
		opts := gitea.MigrateRepoOption{
			RepoName:       data.Name.ValueString(),
			RepoOwner:      data.Username.ValueString(),
			CloneAddr:      cloneAddr,
			Service:        gitea.GitServiceType(data.MigrationService.ValueString()),
			Mirror:         data.Mirror.ValueBool(),
			Private:        data.Private.ValueBool(),
			Description:    data.Description.ValueString(),
			Wiki:           data.HasWiki.ValueBool(),
			Milestones:     data.MigrationMilestones.ValueBool(),
			Labels:         data.MigrationIssueLabels.ValueBool(),
			Issues:         data.HasIssues.ValueBool(),
			PullRequests:   data.HasPullRequests.ValueBool(),
			Releases:       data.MigrationReleases.ValueBool(),
			MirrorInterval: data.MigrationMirrorInterval.ValueString(),
			LFS:            data.MigrationLFS.ValueBool(),
			LFSEndpoint:    data.MigrationLFSEndpoint.ValueString(),
		}

		if data.MigrationServiceAuthName.ValueString() != "" {
			opts.AuthUsername = data.MigrationServiceAuthName.ValueString()
		}
		if data.MigrationServiceAuthPassword.ValueString() != "" {
			opts.AuthPassword = data.MigrationServiceAuthPassword.ValueString()
		}
		if data.MigrationServiceAuthToken.ValueString() != "" {
			opts.AuthToken = data.MigrationServiceAuthToken.ValueString()
		}

		repo, _, err := r.client.MigrateRepo(opts)
		if err != nil {
			return nil, err
		}

		return r.applyDefaultMergeStyle(repo, data)
	}

	if data.SourceTemplate.ValueString() != "" {
		repoSource := strings.Split(data.SourceTemplate.ValueString(), "/")
		if len(repoSource) != 2 {
			return nil, errors.New("invalid source template format")
		}

		templateItems := listToStringSlice(ctx, data.SourceTemplateItems)

		opts := gitea.CreateRepoFromTemplateOption{
			Name:        data.Name.ValueString(),
			Owner:       data.Username.ValueString(),
			Description: data.Description.ValueString(),
			Private:     data.Private.ValueBool(),
			GitContent:  slices.Contains(templateItems, "gitcontent"),
			GitHooks:    slices.Contains(templateItems, "githooks"),
			Webhooks:    slices.Contains(templateItems, "webhooks"),
			Topics:      slices.Contains(templateItems, "topics"),
			Avatar:      slices.Contains(templateItems, "avatar"),
			Labels:      slices.Contains(templateItems, "labels"),
		}

		repo, _, err := r.client.CreateRepoFromTemplate(repoSource[0], repoSource[1], opts)
		if err != nil {
			return nil, err
		}

		return r.applyDefaultMergeStyle(repo, data)
	}

	opts := gitea.CreateRepoOption{
		Name:          data.Name.ValueString(),
		Description:   data.Description.ValueString(),
		Private:       data.Private.ValueBool(),
		IssueLabels:   data.IssueLabels.ValueString(),
		AutoInit:      data.AutoInit.ValueBool(),
		Template:      data.RepoTemplate.ValueBool(),
		Gitignores:    data.Gitignores.ValueString(),
		License:       data.License.ValueString(),
		Readme:        data.Readme.ValueString(),
		DefaultBranch: data.DefaultBranch.ValueString(),
		TrustModel:    "default",
	}

	var repo *gitea.Repository

	switch {
	case orgRepo:
		repo, _, err = r.client.CreateOrgRepo(data.Username.ValueString(), opts)
	case hasAdmin:
		repo, _, err = r.client.AdminCreateRepo(data.Username.ValueString(), opts)
	default:
		repo, _, err = r.client.CreateRepo(opts)
	}

	if err != nil {
		return nil, err
	}

	return r.applyDefaultMergeStyle(repo, data)
}

func (r *GiteaRepositoryResource) applyDefaultMergeStyle(repo *gitea.Repository, data *GiteaRepositoryResourceModel) (*gitea.Repository, error) {
	if repo == nil || data.DefaultMergeStyle.IsNull() || data.DefaultMergeStyle.ValueString() == "" {
		return repo, nil
	}

	mergeStyle := gitea.MergeStyle(data.DefaultMergeStyle.ValueString())
	opts := gitea.EditRepoOption{
		DefaultMergeStyle: &mergeStyle,
	}

	updated, _, err := r.client.EditRepo(repo.Owner.UserName, repo.Name, opts)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (r *GiteaRepositoryResource) archiveRepository(data *GiteaRepositoryResourceModel) error {
	name := data.Name.ValueString()
	description := data.Description.ValueString()
	website := data.Website.ValueString()
	private := data.Private.ValueBool()
	template := data.RepoTemplate.ValueBool()
	hasIssues := data.HasIssues.ValueBool()
	hasWiki := data.HasWiki.ValueBool()
	defaultBranch := data.DefaultBranch.ValueString()
	hasPRs := data.HasPullRequests.ValueBool()
	hasProjects := data.HasProjects.ValueBool()
	ignoreWhitespaceConflicts := data.IgnoreWhitespaceConflicts.ValueBool()
	allowMerge := data.AllowMerge.ValueBool()
	allowRebase := data.AllowRebase.ValueBool()
	allowRebaseMerge := data.AllowRebaseMerge.ValueBool()
	allowSquash := data.AllowSquash.ValueBool()
	allowManualMerge := data.AllowManualMerge.ValueBool()
	autodetectManualMerge := data.AutodetectManualMerge.ValueBool()
	archived := true

	opts := gitea.EditRepoOption{
		Name:                      &name,
		Description:               &description,
		Website:                   &website,
		Private:                   &private,
		Template:                  &template,
		HasIssues:                 &hasIssues,
		HasWiki:                   &hasWiki,
		DefaultBranch:             &defaultBranch,
		HasPullRequests:           &hasPRs,
		HasProjects:               &hasProjects,
		IgnoreWhitespaceConflicts: &ignoreWhitespaceConflicts,
		AllowMerge:                &allowMerge,
		AllowRebase:               &allowRebase,
		AllowRebaseMerge:          &allowRebaseMerge,
		AllowSquash:               &allowSquash,
		AllowManualMerge:          &allowManualMerge,
		AutodetectManualMerge:     &autodetectManualMerge,
		Archived:                  &archived,
	}

	_, _, err := r.client.EditRepo(data.Username.ValueString(), data.Name.ValueString(), opts)

	return err
}

func searchUserByName(c *gitea.Client, name string) (*gitea.User, error) {
	for page := 1; page <= maxPaginatedPages; page++ {
		users, _, err := c.AdminListUsers(gitea.AdminListUsersOptions{
			ListOptions: gitea.ListOptions{
				Page:     page,
				PageSize: 50,
			},
		})
		if err != nil {
			return nil, err
		}

		if len(users) == 0 {
			return nil, fmt.Errorf("user with name %s could not be found", name)
		}

		for _, user := range users {
			if user.UserName == name {
				return user, nil
			}
		}
	}

	return nil, fmt.Errorf("user with name %s could not be found", name)
}

func setRepoResourceData(repo *gitea.Repository, data *GiteaRepositoryResourceModel) {
	data.ID = types.StringValue(fmt.Sprintf("%d", repo.ID))
	if repo.Owner != nil {
		data.Username = types.StringValue(repo.Owner.UserName)
	}
	data.Name = types.StringValue(repo.Name)
	data.Description = types.StringValue(repo.Description)
	data.CloneURL = types.StringValue(repo.CloneURL)
	data.HTMLURL = types.StringValue(repo.HTMLURL)
	data.SSHURL = types.StringValue(repo.SSHURL)
	data.Private = types.BoolValue(repo.Private)
	data.RepoTemplate = types.BoolValue(repo.Template)
	data.Mirror = types.BoolValue(repo.Mirror)
	data.Website = types.StringValue(repo.Website)
	data.DefaultBranch = types.StringValue(repo.DefaultBranch)
	data.Created = types.StringValue(timeToString(repo.Created))
	data.Updated = types.StringValue(timeToString(repo.Updated))
	data.HasIssues = types.BoolValue(repo.HasIssues)
	data.HasWiki = types.BoolValue(repo.HasWiki)
	data.HasPullRequests = types.BoolValue(repo.HasPullRequests)
	data.HasProjects = types.BoolValue(repo.HasProjects)
	data.IgnoreWhitespaceConflicts = types.BoolValue(repo.IgnoreWhitespaceConflicts)
	data.AllowMerge = types.BoolValue(repo.AllowMerge)
	data.AllowRebase = types.BoolValue(repo.AllowRebase)
	data.AllowRebaseMerge = types.BoolValue(repo.AllowRebaseMerge)
	data.AllowSquash = types.BoolValue(repo.AllowSquash)
	data.Archived = types.BoolValue(repo.Archived)
	data.DefaultMergeStyle = types.StringValue(string(repo.DefaultMergeStyle))
	data.MigrationMirrorInterval = types.StringValue(repo.MirrorInterval)
	if repo.Permissions != nil {
		data.PermissionAdmin = types.BoolValue(repo.Permissions.Admin)
		data.PermissionPush = types.BoolValue(repo.Permissions.Push)
		data.PermissionPull = types.BoolValue(repo.Permissions.Pull)
	}
}

func strPtr(v string) *string {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}
