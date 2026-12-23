package provider

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &GiteaRepositoryBranchResource{}
	_ resource.ResourceWithImportState = &GiteaRepositoryBranchResource{}
)

func NewGiteaRepositoryBranchResource() resource.Resource {
	return &GiteaRepositoryBranchResource{}
}

type GiteaRepositoryBranchResource struct {
	client *gitea.Client
}

type GiteaRepositoryBranchResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Repository types.Int64  `tfsdk:"repository"`
}

func (r *GiteaRepositoryBranchResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_branch"
}

func (r *GiteaRepositoryBranchResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_repository_branch` manages a branch for a single `gitea_repository`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The branch ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the created branch.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"repository": schema.Int64Attribute{
				Required:    true,
				Description: "The ID of the target repository.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *GiteaRepositoryBranchResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaRepositoryBranchResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaRepositoryBranchResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	repo, _, err := r.client.GetRepoByID(data.Repository.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository", err.Error())
		return
	}

	rb, _, err := r.client.CreateBranch(repo.Owner.UserName, repo.Name, gitea.CreateBranchOption{
		BranchName: data.Name.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create branch", err.Error())
		return
	}

	data.ID = types.StringValue(fmt.Sprintf("%d/%s", repo.ID, data.Name.ValueString()))

	setRepoBranchResourceData(rb, repo.ID, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryBranchResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaRepositoryBranchResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hasID, repoID, branchID, err := repoBranchIDParts(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse branch ID", err.Error())
		return
	}
	if !hasID {
		resp.State.RemoveResource(ctx)
		return
	}

	repo, respGet, err := r.client.GetRepoByID(repoID)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read repository", err.Error())
		return
	}

	branch, respGet, err := r.client.GetRepoBranch(repo.Owner.UserName, repo.Name, branchID)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read branch", err.Error())
		return
	}

	setRepoBranchResourceData(branch, repoID, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryBranchResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaRepositoryBranchResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryBranchResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaRepositoryBranchResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hasID, repoID, branchID, err := repoBranchIDParts(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse branch ID", err.Error())
		return
	}
	if !hasID {
		return
	}

	repo, respGet, err := r.client.GetRepoByID(repoID)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			return
		}
		resp.Diagnostics.AddError("Failed to read repository", err.Error())
		return
	}

	deleted, respGet, err := r.client.DeleteRepoBranch(repo.Owner.UserName, repo.Name, branchID)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			return
		}
		resp.Diagnostics.AddError("Failed to delete branch", err.Error())
		return
	}
	if !deleted {
		resp.Diagnostics.AddError("Failed to delete branch", fmt.Sprintf("branch %q was not deleted", branchID))
	}
}

func (r *GiteaRepositoryBranchResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func repoBranchIDParts(id string) (bool, int64, string, error) {
	parts := strings.SplitN(id, "/", 2)
	if len(parts) != 2 {
		return false, 0, "", nil
	}

	repoID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return false, 0, "", err
	}

	return true, repoID, parts[1], nil
}

func setRepoBranchResourceData(rb *gitea.Branch, repoID int64, data *GiteaRepositoryBranchResourceModel) {
	data.Name = types.StringValue(rb.Name)
	data.Repository = types.Int64Value(repoID)
}
