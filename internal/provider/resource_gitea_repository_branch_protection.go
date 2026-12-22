package provider

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
)

var (
	_ resource.Resource                = &GiteaRepositoryBranchProtectionResource{}
	_ resource.ResourceWithImportState = &GiteaRepositoryBranchProtectionResource{}
)

func NewGiteaRepositoryBranchProtectionResource() resource.Resource {
	return &GiteaRepositoryBranchProtectionResource{}
}

type GiteaRepositoryBranchProtectionResource struct {
	client *gitea.Client
}

type GiteaRepositoryBranchProtectionResourceModel struct {
	ID                                 types.String `tfsdk:"id"`
	Username                           types.String `tfsdk:"username"`
	Name                               types.String `tfsdk:"name"`
	RuleName                           types.String `tfsdk:"rule_name"`
	ProtectedFilePatterns              types.String `tfsdk:"protected_file_patterns"`
	UnprotectedFilePatterns            types.String `tfsdk:"unprotected_file_patterns"`
	EnablePush                         types.Bool   `tfsdk:"enable_push"`
	EnablePushWhitelist                types.Bool   `tfsdk:"enable_push_whitelist"`
	PushWhitelistUsers                 types.List   `tfsdk:"push_whitelist_users"`
	PushWhitelistTeams                 types.List   `tfsdk:"push_whitelist_teams"`
	PushWhitelistDeployKeys            types.Bool   `tfsdk:"push_whitelist_deploy_keys"`
	RequireSignedCommits               types.Bool   `tfsdk:"require_signed_commits"`
	RequiredApprovals                  types.Int64  `tfsdk:"required_approvals"`
	EnableApprovalWhitelist            types.Bool   `tfsdk:"enable_approval_whitelist"`
	ApprovalWhitelistUsers             types.List   `tfsdk:"approval_whitelist_users"`
	ApprovalWhitelistTeams             types.List   `tfsdk:"approval_whitelist_teams"`
	DismissStaleApprovals              types.Bool   `tfsdk:"dismiss_stale_approvals"`
	EnableStatusCheck                  types.Bool   `tfsdk:"enable_status_check"`
	StatusCheckPatterns                types.List   `tfsdk:"status_check_patterns"`
	EnableMergeWhitelist               types.Bool   `tfsdk:"enable_merge_whitelist"`
	MergeWhitelistUsers                types.List   `tfsdk:"merge_whitelist_users"`
	MergeWhitelistTeams                types.List   `tfsdk:"merge_whitelist_teams"`
	BlockMergeOnRejectedReviews        types.Bool   `tfsdk:"block_merge_on_rejected_reviews"`
	BlockMergeOnOfficialReviewRequests types.Bool   `tfsdk:"block_merge_on_official_review_requests"`
	BlockMergeOnOutdatedBranch         types.Bool   `tfsdk:"block_merge_on_outdated_branch"`
	BlockAdminMergeOverride            types.Bool   `tfsdk:"block_admin_merge_override"`
	UpdatedAt                          types.String `tfsdk:"updated_at"`
	CreatedAt                          types.String `tfsdk:"created_at"`
}

func (r *GiteaRepositoryBranchProtectionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_branch_protection"
}

func (r *GiteaRepositoryBranchProtectionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This resource allows you to create and manage branch protections for repositories.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The branch protection ID.",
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
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"rule_name": schema.StringAttribute{
				Required:    true,
				Description: "The protected branch name pattern.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"protected_file_patterns": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "The protected file patterns (separated using semicolon `;`).",
			},
			"unprotected_file_patterns": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "The unprotected file patterns (separated using semicolon `;`).",
			},
			"enable_push": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: `Whether anyone with write access is allowed to push to this branch
								(but not force push). Add allowlisted users or teams to limit
								access.`,
			},
			"enable_push_whitelist": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether a push whitelist is used.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"push_whitelist_users": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "Allowlisted users for pushing. Requires `enable_push` to be set to `true`.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.List{
					listvalidator.AlsoRequires(path.MatchRoot("enable_push")),
				},
			},
			"push_whitelist_teams": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "Allowlisted teams for pushing. Requires `enable_push` to be set to `true`.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.List{
					listvalidator.AlsoRequires(path.MatchRoot("enable_push")),
				},
			},
			"push_whitelist_deploy_keys": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether deploy keys with write access are allowed to push. Requires `enable_push` to be set to `true`.",
				Validators: []validator.Bool{
					boolvalidator.AlsoRequires(path.MatchRoot("enable_push")),
				},
			},
			"require_signed_commits": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether to reject pushes to this branch if they are unsigned or unverifiable.",
			},
			"required_approvals": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(0),
				Description: "The number of approvals required to merge a pull request.",
			},
			"enable_approval_whitelist": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether an approval whitelist is used.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"approval_whitelist_users": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: `Only reviews from allowlisted users will count to the required
								approvals. Without approval allowlist, reviews from anyone with
								write access count to the required approvals.`,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"approval_whitelist_teams": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: `Only reviews from allowlisted teams will count to the required
								approvals. Without approval allowlist, reviews from anyone with
								write access count to the required approvals.`,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"dismiss_stale_approvals": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: `Whether old approvals are dismissed when new commits that change the content of the pull request
								are pushed to the branch.`,
			},
			"enable_status_check": schema.BoolAttribute{
				Computed: true,
				Description: `Whether status checks are required to pass before merging. When enabled,
								commits must first be pushed to another branch, then merged
								or pushed directly to a branch that matches this rule after
								status checks have passed. If no contexts are matched, the
								last commit must be successful regardless of context.`,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"status_check_patterns": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: `The patterns that specify which status checks must pass before
								branches can be merged into a branch that matches this rule.
								Each line specifies a pattern. Patterns cannot be empty.`,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"enable_merge_whitelist": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether a merge whitelist is used.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"merge_whitelist_users": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "Allow only allowlisted users to merge pull requests into this branch.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"merge_whitelist_teams": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "Allow only allowlisted teams to merge pull requests into this branch.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"block_merge_on_rejected_reviews": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: `Whether merging is prevented when changes are
								requested by official reviewers, even if there are enough
								approvals.`,
			},
			"block_merge_on_official_review_requests": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: `Whether merging is prevented when it has official
								review requests, even if there are enough approvals.`,
			},
			"block_merge_on_outdated_branch": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether merging is prevented when the head branch is behind the base branch.",
			},
			"block_admin_merge_override": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether admins are prevented from bypassing branch protection rules when merging.",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "The branch protection update timestamp.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The branch protection creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *GiteaRepositoryBranchProtectionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaRepositoryBranchProtectionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaRepositoryBranchProtectionResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	user := data.Username.ValueString()
	repo := data.Name.ValueString()

	enablePushWhitelist, pushUsers, pushTeams := generateWhitelist(ctx, data.PushWhitelistUsers, data.PushWhitelistTeams, data.PushWhitelistDeployKeys.ValueBool())
	enableMergeWhitelist, mergeUsers, mergeTeams := generateWhitelist(ctx, data.MergeWhitelistUsers, data.MergeWhitelistTeams, false)
	enableApprovalsWhitelist, approvalUsers, approvalTeams := generateWhitelist(ctx, data.ApprovalWhitelistUsers, data.ApprovalWhitelistTeams, false)

	statusCheckContexts := listToStringSlice(ctx, data.StatusCheckPatterns)

	enableStatusCheck := len(statusCheckContexts) > 0

	bpOption := gitea.CreateBranchProtectionOption{
		BranchName:                    data.RuleName.ValueString(),
		RuleName:                      data.RuleName.ValueString(),
		EnablePush:                    data.EnablePush.ValueBool(),
		EnablePushWhitelist:           enablePushWhitelist,
		PushWhitelistUsernames:        pushUsers,
		PushWhitelistTeams:            pushTeams,
		PushWhitelistDeployKeys:       data.PushWhitelistDeployKeys.ValueBool(),
		EnableMergeWhitelist:          enableMergeWhitelist,
		MergeWhitelistUsernames:       mergeUsers,
		MergeWhitelistTeams:           mergeTeams,
		EnableStatusCheck:             enableStatusCheck,
		StatusCheckContexts:           statusCheckContexts,
		RequiredApprovals:             data.RequiredApprovals.ValueInt64(),
		EnableApprovalsWhitelist:      enableApprovalsWhitelist,
		ApprovalsWhitelistUsernames:   approvalUsers,
		ApprovalsWhitelistTeams:       approvalTeams,
		BlockOnRejectedReviews:        data.BlockMergeOnRejectedReviews.ValueBool(),
		BlockOnOfficialReviewRequests: data.BlockMergeOnOfficialReviewRequests.ValueBool(),
		BlockOnOutdatedBranch:         data.BlockMergeOnOutdatedBranch.ValueBool(),
		DismissStaleApprovals:         data.DismissStaleApprovals.ValueBool(),
		RequireSignedCommits:          data.RequireSignedCommits.ValueBool(),
		ProtectedFilePatterns:         data.ProtectedFilePatterns.ValueString(),
		UnprotectedFilePatterns:       data.UnprotectedFilePatterns.ValueString(),
		BlockAdminMergeOverride:       data.BlockAdminMergeOverride.ValueBool(),
	}

	bp, _, err := r.client.CreateBranchProtection(user, repo, bpOption)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create branch protection", err.Error())
		return
	}

	setRepositoryBranchProtectionData(ctx, bp, user, repo, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryBranchProtectionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaRepositoryBranchProtectionResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	user := data.Username.ValueString()
	repo := data.Name.ValueString()
	ruleName := data.RuleName.ValueString()

	bp, respGet, err := r.client.GetBranchProtection(user, repo, ruleName)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read branch protection", err.Error())
		return
	}

	setRepositoryBranchProtectionData(ctx, bp, user, repo, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryBranchProtectionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaRepositoryBranchProtectionResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	user := data.Username.ValueString()
	repo := data.Name.ValueString()
	ruleName := data.RuleName.ValueString()

	enablePushWhitelist, pushUsers, pushTeams := generateWhitelist(ctx, data.PushWhitelistUsers, data.PushWhitelistTeams, data.PushWhitelistDeployKeys.ValueBool())
	enableMergeWhitelist, mergeUsers, mergeTeams := generateWhitelist(ctx, data.MergeWhitelistUsers, data.MergeWhitelistTeams, false)
	enableApprovalsWhitelist, approvalUsers, approvalTeams := generateWhitelist(ctx, data.ApprovalWhitelistUsers, data.ApprovalWhitelistTeams, false)

	statusCheckContexts := listToStringSlice(ctx, data.StatusCheckPatterns)

	enablePush := enablePushWhitelist || data.EnablePush.ValueBool()

	pushWhitelistDeployKeys := data.PushWhitelistDeployKeys.ValueBool()

	enableStatusCheck := len(statusCheckContexts) > 0

	requiredApprovals := data.RequiredApprovals.ValueInt64()

	bpOption := gitea.EditBranchProtectionOption{
		EnablePush:                    &enablePush,
		EnablePushWhitelist:           &enablePushWhitelist,
		PushWhitelistUsernames:        pushUsers,
		PushWhitelistTeams:            pushTeams,
		PushWhitelistDeployKeys:       &pushWhitelistDeployKeys,
		EnableMergeWhitelist:          &enableMergeWhitelist,
		MergeWhitelistUsernames:       mergeUsers,
		MergeWhitelistTeams:           mergeTeams,
		EnableStatusCheck:             &enableStatusCheck,
		StatusCheckContexts:           statusCheckContexts,
		RequiredApprovals:             &requiredApprovals,
		EnableApprovalsWhitelist:      &enableApprovalsWhitelist,
		ApprovalsWhitelistUsernames:   approvalUsers,
		ApprovalsWhitelistTeams:       approvalTeams,
		BlockOnRejectedReviews:        boolPtr(data.BlockMergeOnRejectedReviews.ValueBool()),
		BlockOnOfficialReviewRequests: boolPtr(data.BlockMergeOnOfficialReviewRequests.ValueBool()),
		BlockOnOutdatedBranch:         boolPtr(data.BlockMergeOnOutdatedBranch.ValueBool()),
		DismissStaleApprovals:         boolPtr(data.DismissStaleApprovals.ValueBool()),
		RequireSignedCommits:          boolPtr(data.RequireSignedCommits.ValueBool()),
		ProtectedFilePatterns:         strPtr(data.ProtectedFilePatterns.ValueString()),
		UnprotectedFilePatterns:       strPtr(data.UnprotectedFilePatterns.ValueString()),
		BlockAdminMergeOverride:       boolPtr(data.BlockAdminMergeOverride.ValueBool()),
	}

	bp, _, err := r.client.EditBranchProtection(user, repo, ruleName, bpOption)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update branch protection", err.Error())
		return
	}

	setRepositoryBranchProtectionData(ctx, bp, user, repo, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryBranchProtectionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaRepositoryBranchProtectionResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.DeleteBranchProtection(data.Username.ValueString(), data.Name.ValueString(), data.RuleName.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to delete branch protection", err.Error())
	}
}

func (r *GiteaRepositoryBranchProtectionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	owner, repo, ruleName, err := parseBranchProtectionImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Failed to import branch protection",
			err.Error(),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("username"), owner)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), repo)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("rule_name"), ruleName)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), ruleName)...)
}

func parseBranchProtectionImportID(id string) (string, string, string, error) {
	parts := strings.SplitN(id, "/", 3)
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("unexpected ID format (%q), expected <username>/<repo>/<rule_name>", id)
	}

	return parts[0], parts[1], parts[2], nil
}

func generateWhitelist(ctx context.Context, users, teams types.List, deployKeys bool) (bool, []string, []string) {
	userList := listToStringSlice(ctx, users)
	teamList := listToStringSlice(ctx, teams)

	enabled := len(userList)+len(teamList) > 0 || deployKeys

	return enabled, userList, teamList
}

func setRepositoryBranchProtectionData(ctx context.Context, bp *gitea.BranchProtection, user, repo string, data *GiteaRepositoryBranchProtectionResourceModel) {
	data.ID = types.StringValue(bp.RuleName)
	data.Username = types.StringValue(user)
	data.Name = types.StringValue(repo)
	data.ProtectedFilePatterns = types.StringValue(bp.ProtectedFilePatterns)
	data.UnprotectedFilePatterns = types.StringValue(bp.UnprotectedFilePatterns)
	data.EnablePush = types.BoolValue(bp.EnablePush)
	data.EnablePushWhitelist = types.BoolValue(bp.EnablePushWhitelist)
	data.PushWhitelistUsers = stringSliceToListValue(ctx, bp.PushWhitelistUsernames)
	data.PushWhitelistTeams = stringSliceToListValue(ctx, bp.PushWhitelistTeams)
	data.PushWhitelistDeployKeys = types.BoolValue(bp.PushWhitelistDeployKeys)
	data.RequireSignedCommits = types.BoolValue(bp.RequireSignedCommits)
	data.RequiredApprovals = types.Int64Value(bp.RequiredApprovals)
	data.EnableApprovalWhitelist = types.BoolValue(bp.EnableApprovalsWhitelist)
	data.ApprovalWhitelistUsers = stringSliceToListValue(ctx, bp.ApprovalsWhitelistUsernames)
	data.ApprovalWhitelistTeams = stringSliceToListValue(ctx, bp.ApprovalsWhitelistTeams)
	data.DismissStaleApprovals = types.BoolValue(bp.DismissStaleApprovals)
	data.EnableStatusCheck = types.BoolValue(bp.EnableStatusCheck)
	data.StatusCheckPatterns = stringSliceToListValue(ctx, bp.StatusCheckContexts)
	data.EnableMergeWhitelist = types.BoolValue(bp.EnableMergeWhitelist)
	data.MergeWhitelistUsers = stringSliceToListValue(ctx, bp.MergeWhitelistUsernames)
	data.MergeWhitelistTeams = stringSliceToListValue(ctx, bp.MergeWhitelistTeams)
	data.BlockMergeOnRejectedReviews = types.BoolValue(bp.BlockOnRejectedReviews)
	data.BlockMergeOnOfficialReviewRequests = types.BoolValue(bp.BlockOnOfficialReviewRequests)
	data.BlockMergeOnOutdatedBranch = types.BoolValue(bp.BlockOnOutdatedBranch)
	data.BlockAdminMergeOverride = types.BoolValue(bp.BlockAdminMergeOverride)
	data.UpdatedAt = types.StringValue(timeToString(bp.Updated))
	data.CreatedAt = types.StringValue(timeToString(bp.Created))
}
