package provider

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &GiteaRepositoryCollaboratorResource{}
	_ resource.ResourceWithImportState = &GiteaRepositoryCollaboratorResource{}
)

func NewGiteaRepositoryCollaboratorResource() resource.Resource {
	return &GiteaRepositoryCollaboratorResource{}
}

type GiteaRepositoryCollaboratorResource struct {
	client *gitea.Client
}

type GiteaRepositoryCollaboratorResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Owner      types.String `tfsdk:"owner"`
	Repo       types.String `tfsdk:"repo"`
	Username   types.String `tfsdk:"username"`
	Permission types.String `tfsdk:"permission"`
}

func (r *GiteaRepositoryCollaboratorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_collaborator"
}

func (r *GiteaRepositoryCollaboratorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_repository_collaborator` manages a single collaborator's access to a repository without requiring team creation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The collaborator ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"owner": schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"repo": schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The username of the collaborator to add.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"permission": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("read"),
				Description: "The permission level for the collaborator: `read`, `write`, or `admin`.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(gitea.AccessModeRead),
						string(gitea.AccessModeWrite),
						string(gitea.AccessModeAdmin),
					),
				},
			},
		},
	}
}

func (r *GiteaRepositoryCollaboratorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaRepositoryCollaboratorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaRepositoryCollaboratorResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.addCollaborator(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to create repository collaborator", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryCollaboratorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaRepositoryCollaboratorResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, repo, username, err := parseCollaboratorID(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse collaborator ID", err.Error())
		return
	}

	isCollab, respGet, err := r.client.IsCollaborator(owner, repo, username)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read repository collaborator", err.Error())
		return
	}
	if !isCollab {
		resp.State.RemoveResource(ctx)
		return
	}

	permResult, _, err := r.client.CollaboratorPermission(owner, repo, username)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository collaborator permission", err.Error())
		return
	}

	setRepositoryCollaboratorData(owner, repo, username, string(permResult.Permission), &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryCollaboratorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaRepositoryCollaboratorResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.addCollaborator(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to update repository collaborator", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryCollaboratorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaRepositoryCollaboratorResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.DeleteCollaborator(data.Owner.ValueString(), data.Repo.ValueString(), data.Username.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to delete repository collaborator", err.Error())
	}
}

func (r *GiteaRepositoryCollaboratorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *GiteaRepositoryCollaboratorResource) addCollaborator(_ context.Context, data *GiteaRepositoryCollaboratorResourceModel) error {
	owner := data.Owner.ValueString()
	repo := data.Repo.ValueString()
	username := data.Username.ValueString()
	permission := gitea.AccessMode(data.Permission.ValueString())

	_, err := r.client.AddCollaborator(owner, repo, username, gitea.AddCollaboratorOption{
		Permission: &permission,
	})
	if err != nil {
		return err
	}

	setRepositoryCollaboratorData(owner, repo, username, string(permission), data)

	return nil
}

func parseCollaboratorID(id string) (string, string, string, error) {
	parts := strings.SplitN(id, "/", 3)
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("invalid collaborator ID format: %s (expected owner/repo/username)", id)
	}

	return parts[0], parts[1], parts[2], nil
}

func setRepositoryCollaboratorData(owner, repo, username, permission string, data *GiteaRepositoryCollaboratorResourceModel) {
	data.ID = types.StringValue(fmt.Sprintf("%s/%s/%s", owner, repo, username))
	data.Owner = types.StringValue(owner)
	data.Repo = types.StringValue(repo)
	data.Username = types.StringValue(username)
	data.Permission = types.StringValue(permission)
}
