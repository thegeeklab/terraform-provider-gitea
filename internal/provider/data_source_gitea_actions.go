package provider

import (
	"context"
	"fmt"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func actionScopeDataSourceAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		actionScopeField: schema.StringAttribute{
			Required:    true,
			Description: "The Actions scope: `admin`, `user`, `org` or `repo`.",
			Validators: []validator.String{
				stringvalidator.OneOf("admin", "user", "org", "repo"),
			},
		},
		actionOrgField: schema.StringAttribute{
			Optional:    true,
			Description: "The organization, when `scope = \"org\"`.",
		},
		repositoryOwnerField: schema.StringAttribute{
			Optional:    true,
			Description: "The repository owner.",
		},
		repositoryNameField: schema.StringAttribute{
			Optional:    true,
			Description: "The repository name.",
		},
	}
}

func resolveScopeFromModel(scope, org, owner, repo types.String) (actionScopeConfig, error) {
	return resolveActionScope(scope.ValueString(), org.ValueString(), owner.ValueString(), repo.ValueString())
}

func listActionRunnersByScope(client *gitea.Client, cfg actionScopeConfig, opt gitea.ListActionRunnersOptions) (*gitea.ActionRunnersResponse, error) {
	switch cfg.Scope {
	case actionScopeAdmin:
		response, _, err := client.ListAdminActionRunners(opt)
		return response, err
	case actionScopeUser:
		response, _, err := client.ListUserActionRunners(opt)
		return response, err
	case actionScopeOrg:
		response, _, err := client.ListOrgActionRunners(cfg.Org, opt)
		return response, err
	case actionScopeRepo:
		response, _, err := client.ListRepoActionRunners(cfg.Owner, cfg.Repo, opt)
		return response, err
	default:
		return nil, fmt.Errorf("unsupported scope %q", cfg.Scope)
	}
}

func listActionRunsByScope(client *gitea.Client, cfg actionScopeConfig, opt gitea.ListRepoActionRunsOptions) (*gitea.ActionWorkflowRunsResponse, error) {
	switch cfg.Scope {
	case actionScopeAdmin:
		response, _, err := client.ListAdminActionRuns(opt)
		return response, err
	case actionScopeUser:
		response, _, err := client.ListUserActionRuns(opt)
		return response, err
	case actionScopeOrg:
		response, _, err := client.ListOrgActionRuns(cfg.Org, opt)
		return response, err
	case actionScopeRepo:
		response, _, err := client.ListRepoActionRuns(cfg.Owner, cfg.Repo, opt)
		return response, err
	default:
		return nil, fmt.Errorf("unsupported scope %q", cfg.Scope)
	}
}

func listActionJobsByScope(client *gitea.Client, cfg actionScopeConfig, runID int64, opt gitea.ListRepoActionJobsOptions) (*gitea.ActionWorkflowJobsResponse, error) {
	switch cfg.Scope {
	case actionScopeAdmin:
		response, _, err := client.ListAdminActionJobs(opt)
		return response, err
	case actionScopeUser:
		response, _, err := client.ListUserActionJobs(opt)
		return response, err
	case actionScopeOrg:
		response, _, err := client.ListOrgActionJobs(cfg.Org, opt)
		return response, err
	case actionScopeRepo:
		if runID != 0 {
			response, _, err := client.ListRepoActionRunJobs(cfg.Owner, cfg.Repo, runID, opt)
			return response, err
		}
		response, _, err := client.ListRepoActionJobs(cfg.Owner, cfg.Repo, opt)
		return response, err
	default:
		return nil, fmt.Errorf("unsupported scope %q", cfg.Scope)
	}
}

var _ datasource.DataSource = &GiteaActionsRunnersDataSource{}

func NewGiteaActionsRunnersDataSource() datasource.DataSource {
	return &GiteaActionsRunnersDataSource{}
}

type GiteaActionsRunnersDataSource struct {
	client *gitea.Client
}

type GiteaActionsRunnersDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	Scope           types.String `tfsdk:"scope"`
	Org             types.String `tfsdk:"org"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	Disabled        types.Bool   `tfsdk:"disabled"`
	Runners         types.List   `tfsdk:"runners"`
	TotalCount      types.Int64  `tfsdk:"total_count"`
}

func (d *GiteaActionsRunnersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_actions_runners"
}

func (d *GiteaActionsRunnersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := actionScopeDataSourceAttributes()
	attrs["id"] = schema.StringAttribute{
		Computed:    true,
		Description: "The Actions runners resource ID.",
	}
	attrs["disabled"] = schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to filter runners by their disabled state.",
	}
	attrs["runners"] = schema.ListAttribute{
		Computed:    true,
		Description: "The matching Actions runners.",
		ElementType: runnerModelType,
	}
	attrs["total_count"] = schema.Int64Attribute{
		Computed:    true,
		Description: "The total number of runners returned.",
	}

	resp.Schema = schema.Schema{
		Description: "Lists Actions runners for the selected scope.",
		Attributes:  attrs,
	}
}

func (d *GiteaActionsRunnersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaActionsRunnersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaActionsRunnersDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	cfg, err := resolveScopeFromModel(data.Scope, data.Org, data.RepositoryOwner, data.Repository)
	if err != nil {
		resp.Diagnostics.AddError("Failed to resolve Actions scope", err.Error())
		return
	}

	if err := requireVersion(d.client, ">= 1.25.0", "actions runners"); err != nil {
		resp.Diagnostics.AddError("Unsupported Gitea version", err.Error())
		return
	}

	var disabled *bool
	if !data.Disabled.IsNull() && !data.Disabled.IsUnknown() {
		v := data.Disabled.ValueBool()
		disabled = &v
	}

	runners, err := collectPaginated(func(page int) ([]*gitea.ActionRunner, error) {
		response, callErr := listActionRunnersByScope(d.client, cfg, gitea.ListActionRunnersOptions{
			ListOptions: gitea.ListOptions{Page: page, PageSize: 100},
			Disabled:    disabled,
		})
		if callErr != nil {
			return nil, callErr
		}
		return response.Runners, nil
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read Actions runners", err.Error())
		return
	}

	runnersList, diags := runnersListValue(ctx, runners)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildResourceID(cfg.Scope, cfg.Org, cfg.Owner, cfg.Repo))
	data.Runners = runnersList
	data.TotalCount = types.Int64Value(int64(len(runners)))

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

var _ datasource.DataSource = &GiteaActionsRunsDataSource{}

func NewGiteaActionsRunsDataSource() datasource.DataSource {
	return &GiteaActionsRunsDataSource{}
}

type GiteaActionsRunsDataSource struct {
	client *gitea.Client
}

type GiteaActionsRunsDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	Scope           types.String `tfsdk:"scope"`
	Org             types.String `tfsdk:"org"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	Branch          types.String `tfsdk:"branch"`
	Event           types.String `tfsdk:"event"`
	Status          types.String `tfsdk:"status"`
	Actor           types.String `tfsdk:"actor"`
	HeadSHA         types.String `tfsdk:"head_sha"`
	WorkflowRuns    types.List   `tfsdk:"workflow_runs"`
	TotalCount      types.Int64  `tfsdk:"total_count"`
}

func (d *GiteaActionsRunsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_actions_runs"
}

func (d *GiteaActionsRunsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := actionScopeDataSourceAttributes()
	attrs["id"] = schema.StringAttribute{
		Computed:    true,
		Description: "The Actions runs resource ID.",
	}
	attrs["branch"] = schema.StringAttribute{
		Optional:    true,
		Description: "The branch to filter workflow runs by.",
	}
	attrs["event"] = schema.StringAttribute{
		Optional:    true,
		Description: "The event to filter workflow runs by.",
	}
	attrs["status"] = schema.StringAttribute{
		Optional:    true,
		Description: "The status to filter workflow runs by.",
	}
	attrs["actor"] = schema.StringAttribute{
		Optional:    true,
		Description: "The actor to filter workflow runs by.",
	}
	attrs["head_sha"] = schema.StringAttribute{
		Optional:    true,
		Description: "The head SHA to filter workflow runs by.",
	}
	attrs["workflow_runs"] = schema.ListAttribute{
		Computed:    true,
		Description: "The matching workflow runs.",
		ElementType: workflowRunModelType,
	}
	attrs["total_count"] = schema.Int64Attribute{
		Computed:    true,
		Description: "The total number of workflow runs returned.",
	}

	resp.Schema = schema.Schema{
		Description: "Lists Actions workflow runs for the selected scope.",
		Attributes:  attrs,
	}
}

func (d *GiteaActionsRunsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaActionsRunsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaActionsRunsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	cfg, err := resolveScopeFromModel(data.Scope, data.Org, data.RepositoryOwner, data.Repository)
	if err != nil {
		resp.Diagnostics.AddError("Failed to resolve Actions scope", err.Error())
		return
	}

	if err := requireVersion(d.client, ">= 1.26.0", "actions runs"); err != nil {
		resp.Diagnostics.AddError("Unsupported Gitea version", err.Error())
		return
	}

	opt := gitea.ListRepoActionRunsOptions{
		Branch:  data.Branch.ValueString(),
		Event:   data.Event.ValueString(),
		Status:  data.Status.ValueString(),
		Actor:   data.Actor.ValueString(),
		HeadSHA: data.HeadSHA.ValueString(),
	}

	runs, err := collectPaginated(func(page int) ([]*gitea.ActionWorkflowRun, error) {
		opt.ListOptions = gitea.ListOptions{Page: page, PageSize: 100}
		response, callErr := listActionRunsByScope(d.client, cfg, opt)
		if callErr != nil {
			return nil, callErr
		}
		return response.WorkflowRuns, nil
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read Actions runs", err.Error())
		return
	}

	runsList, diags := workflowRunsListValue(ctx, runs)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildResourceID(cfg.Scope, cfg.Org, cfg.Owner, cfg.Repo, data.Branch.ValueString(), data.Event.ValueString(), data.Status.ValueString(), data.Actor.ValueString(), data.HeadSHA.ValueString()))
	data.WorkflowRuns = runsList
	data.TotalCount = types.Int64Value(int64(len(runs)))

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

var _ datasource.DataSource = &GiteaActionsJobsDataSource{}

func NewGiteaActionsJobsDataSource() datasource.DataSource {
	return &GiteaActionsJobsDataSource{}
}

type GiteaActionsJobsDataSource struct {
	client *gitea.Client
}

type GiteaActionsJobsDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	Scope           types.String `tfsdk:"scope"`
	Org             types.String `tfsdk:"org"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	RunID           types.Int64  `tfsdk:"run_id"`
	Status          types.String `tfsdk:"status"`
	Jobs            types.List   `tfsdk:"jobs"`
	TotalCount      types.Int64  `tfsdk:"total_count"`
}

func (d *GiteaActionsJobsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_actions_jobs"
}

func (d *GiteaActionsJobsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := actionScopeDataSourceAttributes()
	attrs["id"] = schema.StringAttribute{
		Computed:    true,
		Description: "The Actions jobs resource ID.",
	}
	attrs[runIDField] = schema.Int64Attribute{
		Optional:    true,
		Description: "The run ID to list jobs for, when `scope = \"repo\"`.",
	}
	attrs["status"] = schema.StringAttribute{
		Optional:    true,
		Description: "The status to filter jobs by.",
	}
	attrs["jobs"] = schema.ListAttribute{
		Computed:    true,
		Description: "The matching Actions jobs.",
		ElementType: workflowJobModelType,
	}
	attrs["total_count"] = schema.Int64Attribute{
		Computed:    true,
		Description: "The total number of jobs returned.",
	}

	resp.Schema = schema.Schema{
		Description: "Lists Actions jobs for the selected scope.",
		Attributes:  attrs,
	}
}

func (d *GiteaActionsJobsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaActionsJobsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaActionsJobsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	cfg, err := resolveScopeFromModel(data.Scope, data.Org, data.RepositoryOwner, data.Repository)
	if err != nil {
		resp.Diagnostics.AddError("Failed to resolve Actions scope", err.Error())
		return
	}

	if err := requireVersion(d.client, ">= 1.26.0", "actions jobs"); err != nil {
		resp.Diagnostics.AddError("Unsupported Gitea version", err.Error())
		return
	}

	runID := data.RunID.ValueInt64()
	if cfg.Scope != actionScopeRepo && runID != 0 {
		resp.Diagnostics.AddError("Invalid configuration", fmt.Sprintf("%s is only supported for scope %q", runIDField, actionScopeRepo))
		return
	}

	opt := gitea.ListRepoActionJobsOptions{
		Status: data.Status.ValueString(),
	}

	jobs, err := collectPaginated(func(page int) ([]*gitea.ActionWorkflowJob, error) {
		opt.ListOptions = gitea.ListOptions{Page: page, PageSize: 100}
		response, callErr := listActionJobsByScope(d.client, cfg, runID, opt)
		if callErr != nil {
			return nil, callErr
		}
		return response.Jobs, nil
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read Actions jobs", err.Error())
		return
	}

	jobsList, diags := jobsListValue(ctx, jobs)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildResourceID(cfg.Scope, cfg.Org, cfg.Owner, cfg.Repo, fmt.Sprintf("%d", runID), data.Status.ValueString()))
	data.Jobs = jobsList
	data.TotalCount = types.Int64Value(int64(len(jobs)))

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

var _ datasource.DataSource = &GiteaRepositoryActionsWorkflowsDataSource{}

func NewGiteaRepositoryActionsWorkflowsDataSource() datasource.DataSource {
	return &GiteaRepositoryActionsWorkflowsDataSource{}
}

type GiteaRepositoryActionsWorkflowsDataSource struct {
	client *gitea.Client
}

type GiteaRepositoryActionsWorkflowsDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	Workflows       types.List   `tfsdk:"workflows"`
	TotalCount      types.Int64  `tfsdk:"total_count"`
}

func (d *GiteaRepositoryActionsWorkflowsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_actions_workflows"
}

func (d *GiteaRepositoryActionsWorkflowsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := repositoryIdentityDataSourceAttributes()
	attrs["id"] = schema.StringAttribute{
		Computed:    true,
		Description: "The repository Actions workflows resource ID.",
	}
	attrs["workflows"] = schema.ListAttribute{
		Computed:    true,
		Description: "The repository workflow definitions.",
		ElementType: workflowModelType,
	}
	attrs["total_count"] = schema.Int64Attribute{
		Computed:    true,
		Description: "The total number of workflows returned.",
	}

	resp.Schema = schema.Schema{
		Description: "Lists repository Actions workflows.",
		Attributes:  attrs,
	}
}

func (d *GiteaRepositoryActionsWorkflowsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaRepositoryActionsWorkflowsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepositoryActionsWorkflowsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := requireVersion(d.client, ">= 1.25.0", "repository actions workflows"); err != nil {
		resp.Diagnostics.AddError("Unsupported Gitea version", err.Error())
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())

	workflows, _, err := d.client.ListRepoActionWorkflows(owner, repo)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository Actions workflows", err.Error())
		return
	}

	workflowsList, diags := workflowsListValue(ctx, workflows.Workflows)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildResourceID(owner, repo))
	data.Workflows = workflowsList
	data.TotalCount = types.Int64Value(int64(len(workflows.Workflows)))

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

var _ datasource.DataSource = &GiteaRepositoryActionsArtifactsDataSource{}

func NewGiteaRepositoryActionsArtifactsDataSource() datasource.DataSource {
	return &GiteaRepositoryActionsArtifactsDataSource{}
}

type GiteaRepositoryActionsArtifactsDataSource struct {
	client *gitea.Client
}

type GiteaRepositoryActionsArtifactsDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	RunID           types.Int64  `tfsdk:"run_id"`
	Name            types.String `tfsdk:"name"`
	Artifacts       types.List   `tfsdk:"artifacts"`
	TotalCount      types.Int64  `tfsdk:"total_count"`
}

func (d *GiteaRepositoryActionsArtifactsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_actions_artifacts"
}

func (d *GiteaRepositoryActionsArtifactsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := repositoryIdentityDataSourceAttributes()
	attrs["id"] = schema.StringAttribute{
		Computed:    true,
		Description: "The repository Actions artifacts resource ID.",
	}
	attrs[runIDField] = schema.Int64Attribute{
		Optional:    true,
		Description: "The run ID to list artifacts for.",
	}
	attrs["name"] = schema.StringAttribute{
		Optional:    true,
		Description: "The name to filter artifacts by.",
	}
	attrs["artifacts"] = schema.ListAttribute{
		Computed:    true,
		Description: "The matching repository artifacts.",
		ElementType: artifactModelType,
	}
	attrs["total_count"] = schema.Int64Attribute{
		Computed:    true,
		Description: "The total number of artifacts returned.",
	}

	resp.Schema = schema.Schema{
		Description: "Lists repository Actions artifacts.",
		Attributes:  attrs,
	}
}

func (d *GiteaRepositoryActionsArtifactsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaRepositoryActionsArtifactsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepositoryActionsArtifactsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := requireVersion(d.client, ">= 1.25.0", "repository actions artifacts"); err != nil {
		resp.Diagnostics.AddError("Unsupported Gitea version", err.Error())
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	runID := data.RunID.ValueInt64()
	name := data.Name.ValueString()

	artifacts, err := collectPaginated(func(page int) ([]*gitea.ActionArtifact, error) {
		opt := gitea.ListActionArtifactsOptions{
			ListOptions: gitea.ListOptions{Page: page, PageSize: 100},
			Name:        name,
		}

		var (
			response *gitea.ActionArtifactsResponse
			callErr  error
		)

		if runID != 0 {
			response, _, callErr = d.client.ListRepoActionRunArtifacts(owner, repo, runID, opt)
		} else {
			response, _, callErr = d.client.ListRepoActionArtifacts(owner, repo, opt)
		}
		if callErr != nil {
			return nil, callErr
		}

		return response.Artifacts, nil
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository Actions artifacts", err.Error())
		return
	}

	artifactsList, diags := artifactsListValue(ctx, artifacts)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildResourceID(owner, repo, fmt.Sprintf("%d", runID), name))
	data.Artifacts = artifactsList
	data.TotalCount = types.Int64Value(int64(len(artifacts)))

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

var _ datasource.DataSource = &GiteaActionsRunnerRegistrationTokenDataSource{}

func NewGiteaActionsRunnerRegistrationTokenDataSource() datasource.DataSource {
	return &GiteaActionsRunnerRegistrationTokenDataSource{}
}

type GiteaActionsRunnerRegistrationTokenDataSource struct {
	client *gitea.Client
}

type GiteaActionsRunnerRegistrationTokenDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	Scope           types.String `tfsdk:"scope"`
	Org             types.String `tfsdk:"org"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	Token           types.String `tfsdk:"token"`
}

func (d *GiteaActionsRunnerRegistrationTokenDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_actions_runner_registration_token"
}

func (d *GiteaActionsRunnerRegistrationTokenDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := actionScopeDataSourceAttributes()
	attrs["id"] = schema.StringAttribute{
		Computed:    true,
		Description: "The Actions runner registration token resource ID.",
	}
	attrs["token"] = schema.StringAttribute{
		Computed:    true,
		Sensitive:   true,
		Description: "The runner registration token.",
	}

	resp.Schema = schema.Schema{
		Description: "Creates and returns an Actions runner registration token for the selected scope.",
		Attributes:  attrs,
	}
}

func (d *GiteaActionsRunnerRegistrationTokenDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaActionsRunnerRegistrationTokenDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaActionsRunnerRegistrationTokenDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	cfg, err := resolveScopeFromModel(data.Scope, data.Org, data.RepositoryOwner, data.Repository)
	if err != nil {
		resp.Diagnostics.AddError("Failed to resolve Actions scope", err.Error())
		return
	}

	if err := requireVersion(d.client, ">= 1.22.0", "actions runner registration token"); err != nil {
		resp.Diagnostics.AddError("Unsupported Gitea version", err.Error())
		return
	}

	var token *gitea.RegistrationToken

	switch cfg.Scope {
	case actionScopeAdmin:
		token, _, err = d.client.CreateAdminActionRunnerRegistrationToken()
	case actionScopeUser:
		token, _, err = d.client.CreateUserActionRunnerRegistrationToken()
	case actionScopeOrg:
		token, _, err = d.client.CreateOrgActionRunnerRegistrationToken(cfg.Org)
	case actionScopeRepo:
		token, _, err = d.client.CreateRepoActionRunnerRegistrationToken(cfg.Owner, cfg.Repo)
	default:
		err = fmt.Errorf("unsupported scope %q", cfg.Scope)
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to create Actions runner registration token", err.Error())
		return
	}

	data.ID = types.StringValue(buildResourceID("runner_registration_token", cfg.Scope, cfg.Org, cfg.Owner, cfg.Repo))
	data.Token = types.StringValue(token.Token)

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

var _ datasource.DataSource = &GiteaRepositoryActionsArtifactDataSource{}

func NewGiteaRepositoryActionsArtifactDataSource() datasource.DataSource {
	return &GiteaRepositoryActionsArtifactDataSource{}
}

type GiteaRepositoryActionsArtifactDataSource struct {
	client *gitea.Client
}

type GiteaRepositoryActionsArtifactDataSourceModel struct {
	ID                 types.String `tfsdk:"id"`
	RepositoryOwner    types.String `tfsdk:"repository_owner"`
	Repository         types.String `tfsdk:"repository"`
	ArtifactID         types.Int64  `tfsdk:"artifact_id"`
	Name               types.String `tfsdk:"name"`
	SizeInBytes        types.Int64  `tfsdk:"size_in_bytes"`
	URL                types.String `tfsdk:"url"`
	ArchiveDownloadURL types.String `tfsdk:"archive_download_url"`
	Expired            types.Bool   `tfsdk:"expired"`
	WorkflowRunID      types.Int64  `tfsdk:"workflow_run_id"`
	CreatedAt          types.String `tfsdk:"created_at"`
	UpdatedAt          types.String `tfsdk:"updated_at"`
	ExpiresAt          types.String `tfsdk:"expires_at"`
}

func (d *GiteaRepositoryActionsArtifactDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_actions_artifact"
}

func (d *GiteaRepositoryActionsArtifactDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := repositoryIdentityDataSourceAttributes()
	attrs["id"] = schema.StringAttribute{
		Computed:    true,
		Description: "The repository Actions artifact resource ID.",
	}
	attrs["artifact_id"] = schema.Int64Attribute{
		Required:    true,
		Description: "The artifact ID.",
	}
	attrs["name"] = schema.StringAttribute{
		Computed:    true,
		Description: "The artifact name.",
	}
	attrs["size_in_bytes"] = schema.Int64Attribute{
		Computed:    true,
		Description: "The artifact size in bytes.",
	}
	attrs["url"] = schema.StringAttribute{
		Computed:    true,
		Description: "The artifact URL.",
	}
	attrs["archive_download_url"] = schema.StringAttribute{
		Computed:    true,
		Description: "The archive download URL.",
	}
	attrs["expired"] = schema.BoolAttribute{
		Computed:    true,
		Description: "Whether the artifact has expired.",
	}
	attrs["workflow_run_id"] = schema.Int64Attribute{
		Computed:    true,
		Description: "The workflow run ID associated with the artifact.",
	}
	attrs[createdAtField] = schema.StringAttribute{
		Computed:    true,
		Description: "The creation timestamp.",
	}
	attrs[updatedAtField] = schema.StringAttribute{
		Computed:    true,
		Description: "The last update timestamp.",
	}
	attrs["expires_at"] = schema.StringAttribute{
		Computed:    true,
		Description: "The expiration timestamp.",
	}

	resp.Schema = schema.Schema{
		Description: "Fetches metadata for a single repository Actions artifact.",
		Attributes:  attrs,
	}
}

func (d *GiteaRepositoryActionsArtifactDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaRepositoryActionsArtifactDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepositoryActionsArtifactDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := requireVersion(d.client, ">= 1.25.0", "repository actions artifact"); err != nil {
		resp.Diagnostics.AddError("Unsupported Gitea version", err.Error())
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	artifactID := data.ArtifactID.ValueInt64()

	artifact, _, err := d.client.GetRepoActionArtifact(owner, repo, artifactID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository Actions artifact", err.Error())
		return
	}

	runID := int64(0)
	if artifact.WorkflowRun != nil {
		runID = artifact.WorkflowRun.ID
	}

	data.ID = types.StringValue(buildResourceID(owner, repo, fmt.Sprintf("%d", artifactID)))
	data.Name = types.StringValue(artifact.Name)
	data.SizeInBytes = types.Int64Value(artifact.SizeInBytes)
	data.URL = types.StringValue(artifact.URL)
	data.ArchiveDownloadURL = types.StringValue(artifact.ArchiveDownloadURL)
	data.Expired = types.BoolValue(artifact.Expired)
	data.WorkflowRunID = types.Int64Value(runID)
	data.CreatedAt = types.StringValue(timeToString(artifact.CreatedAt))
	data.UpdatedAt = types.StringValue(timeToString(artifact.UpdatedAt))
	data.ExpiresAt = types.StringValue(timeToString(artifact.ExpiresAt))

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
