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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &GiteaRepositoryActionsVariableResource{}
	_ resource.ResourceWithImportState = &GiteaRepositoryActionsVariableResource{}
)

func NewGiteaRepositoryActionsVariableResource() resource.Resource {
	return &GiteaRepositoryActionsVariableResource{}
}

type GiteaRepositoryActionsVariableResource struct {
	client *gitea.Client
}

type GiteaRepositoryActionsVariableResourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	VariableName    types.String `tfsdk:"variable_name"`
	Value           types.String `tfsdk:"value"`
}

func (r *GiteaRepositoryActionsVariableResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_actions_variable"
}

func (r *GiteaRepositoryActionsVariableResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_repository_actions_variable` manages a repository Actions variable.\n\n" +
			"Import expects the resource ID in the form `owner:repository:variable_name`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repository_owner": schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"repository": schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"variable_name": schema.StringAttribute{
				Required:    true,
				Description: "The variable name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				Required:    true,
				Description: "The variable value.",
			},
		},
	}
}

func (r *GiteaRepositoryActionsVariableResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaRepositoryActionsVariableResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaRepositoryActionsVariableResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	name := data.VariableName.ValueString()

	if _, err := r.client.CreateRepoActionVariable(owner, repo, name, data.Value.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to create repository Actions variable", err.Error())
		return
	}

	data.ID = types.StringValue(buildThreePartID(owner, repo, name))

	if _, err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read repository Actions variable", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryActionsVariableResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaRepositoryActionsVariableResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	exists, err := r.readModel(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository Actions variable", err.Error())
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryActionsVariableResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaRepositoryActionsVariableResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	name := data.VariableName.ValueString()

	if _, err := r.client.UpdateRepoActionVariable(owner, repo, name, data.Value.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to update repository Actions variable", err.Error())
		return
	}

	if _, err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read repository Actions variable", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryActionsVariableResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaRepositoryActionsVariableResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, repo, name, err := parseThreePartID(data.ID.ValueString(), "repository_owner", "repository", "variable_name")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse repository Actions variable ID", err.Error())
		return
	}

	if _, err := r.client.DeleteRepoActionVariable(owner, repo, name); err != nil {
		resp.Diagnostics.AddError("Failed to delete repository Actions variable", err.Error())
	}
}

func (r *GiteaRepositoryActionsVariableResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *GiteaRepositoryActionsVariableResource) readModel(_ context.Context, data *GiteaRepositoryActionsVariableResourceModel) (bool, error) {
	owner, repo, name, err := parseThreePartID(data.ID.ValueString(), "repository_owner", "repository", "variable_name")
	if err != nil {
		return false, err
	}

	variable, resp, err := r.client.GetRepoActionVariable(owner, repo, name)
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return false, nil
		}

		return false, err
	}

	data.RepositoryOwner = types.StringValue(owner)
	data.Repository = types.StringValue(repo)
	data.VariableName = types.StringValue(name)
	data.Value = types.StringValue(variable.Value)

	return true, nil
}
