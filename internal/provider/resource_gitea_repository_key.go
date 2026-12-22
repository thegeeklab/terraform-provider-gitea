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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &GiteaRepositoryKeyResource{}
	_ resource.ResourceWithImportState = &GiteaRepositoryKeyResource{}
)

func NewGiteaRepositoryKeyResource() resource.Resource {
	return &GiteaRepositoryKeyResource{}
}

type GiteaRepositoryKeyResource struct {
	client *gitea.Client
}

type GiteaRepositoryKeyResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Repository types.Int64  `tfsdk:"repository"`
	Key        types.String `tfsdk:"key"`
	ReadOnly   types.Bool   `tfsdk:"read_only"`
	Title      types.String `tfsdk:"title"`
}

func (r *GiteaRepositoryKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_key"
}

func (r *GiteaRepositoryKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_repository_key` manages a deploy key for a single `gitea_repository`.\n\n" +
			"Every key needs a unique name and unique key, i.e. no key can be added twice to the same repo.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The deploy key ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repository": schema.Int64Attribute{
				Required:    true,
				Description: "The ID of the repository where the deploy key belongs to.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"key": schema.StringAttribute{
				Required:      true,
				Description:   "The armored SSH key to add.",
				PlanModifiers: sshKeyPlanModifiers(),
			},
			"read_only": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether this key has read or read/write access.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"title": schema.StringAttribute{
				Required:    true,
				Description: "The name of the deploy key.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *GiteaRepositoryKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaRepositoryKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaRepositoryKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	repo, _, err := r.client.GetRepoByID(data.Repository.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository", err.Error())
		return
	}

	dk, _, err := r.client.CreateDeployKey(repo.Owner.UserName, repo.Name, gitea.CreateKeyOption{
		Title:    data.Title.ValueString(),
		ReadOnly: data.ReadOnly.ValueBool(),
		Key:      data.Key.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create deploy key", err.Error())
		return
	}

	setRepoKeyResourceData(dk, repo.ID, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaRepositoryKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hasID, repoID, keyID, err := repoKeyIDParts(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse deploy key ID", err.Error())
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

	key, respGet, err := r.client.GetDeployKey(repo.Owner.UserName, repo.Name, keyID)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read deploy key", err.Error())
		return
	}

	setRepoKeyResourceData(key, repoID, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaRepositoryKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaRepositoryKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hasID, repoID, keyID, err := repoKeyIDParts(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse deploy key ID", err.Error())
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

	respDelete, err := r.client.DeleteDeployKey(repo.Owner.UserName, repo.Name, keyID)
	if err != nil && (respDelete == nil || respDelete.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Failed to delete deploy key", err.Error())
	}
}

func (r *GiteaRepositoryKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func repoKeyIDParts(id string) (bool, int64, int64, error) {
	parts := strings.Split(id, "/")
	if len(parts) != 2 {
		return false, 0, 0, nil
	}

	repoID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return false, 0, 0, err
	}

	keyID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return false, 0, 0, err
	}

	return true, repoID, keyID, nil
}

func setRepoKeyResourceData(dk *gitea.DeployKey, repoID int64, data *GiteaRepositoryKeyResourceModel) {
	data.ID = types.StringValue(fmt.Sprintf("%d/%d", repoID, dk.ID))
	data.Repository = types.Int64Value(repoID)
	data.ReadOnly = types.BoolValue(dk.ReadOnly)
	data.Key = types.StringValue(dk.Key)
	data.Title = types.StringValue(dk.Title)
}
