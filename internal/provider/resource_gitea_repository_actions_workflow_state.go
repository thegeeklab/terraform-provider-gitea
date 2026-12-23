package provider

import (
	"context"
	"errors"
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
	_ resource.Resource                = &GiteaRepositoryActionsWorkflowStateResource{}
	_ resource.ResourceWithImportState = &GiteaRepositoryActionsWorkflowStateResource{}
)

func NewGiteaRepositoryActionsWorkflowStateResource() resource.Resource {
	return &GiteaRepositoryActionsWorkflowStateResource{}
}

type GiteaRepositoryActionsWorkflowStateResource struct {
	client *gitea.Client
}

type GiteaRepositoryActionsWorkflowStateResourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	WorkflowID      types.String `tfsdk:"workflow_id"`
	Enabled         types.Bool   `tfsdk:"enabled"`
	Name            types.String `tfsdk:"name"`
	Path            types.String `tfsdk:"path"`
	State           types.String `tfsdk:"state"`
	CreatedAt       types.String `tfsdk:"created_at"`
	UpdatedAt       types.String `tfsdk:"updated_at"`
}

func (r *GiteaRepositoryActionsWorkflowStateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_actions_workflow_state"
}

func (r *GiteaRepositoryActionsWorkflowStateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_repository_actions_workflow_state` manages the enabled state of an existing repository workflow.\n\n" +
			"Deleting the resource only removes it from Terraform state and leaves the remote workflow unchanged.\n\n" +
			"Import expects the resource ID in the form `owner:repo:workflow_id`.",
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
			"workflow_id": schema.StringAttribute{
				Required:    true,
				Description: "The workflow ID or file name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"enabled": schema.BoolAttribute{
				Required:    true,
				Description: "Whether the workflow is enabled.",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "The workflow display name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"path": schema.StringAttribute{
				Computed:    true,
				Description: "The workflow file path.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"state": schema.StringAttribute{
				Computed:    true,
				Description: "The workflow state returned by Gitea.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "The last update timestamp.",
			},
		},
	}
}

func (r *GiteaRepositoryActionsWorkflowStateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaRepositoryActionsWorkflowStateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaRepositoryActionsWorkflowStateResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.setRepositoryWorkflowState(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to set repository workflow state", err.Error())
		return
	}

	data.ID = types.StringValue(buildThreePartID(
		strings.ToLower(data.RepositoryOwner.ValueString()),
		strings.ToLower(data.Repository.ValueString()),
		data.WorkflowID.ValueString(),
	))

	if err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read repository workflow state", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryActionsWorkflowStateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaRepositoryActionsWorkflowStateResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.readModel(ctx, &data); err != nil {
		if errors.Is(err, errNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read repository workflow state", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryActionsWorkflowStateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaRepositoryActionsWorkflowStateResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.setRepositoryWorkflowState(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to set repository workflow state", err.Error())
		return
	}

	if err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read repository workflow state", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryActionsWorkflowStateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaRepositoryActionsWorkflowStateResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, _, _, err := parseThreePartID(data.ID.ValueString(), repositoryOwnerField, repositoryNameField, workflowIDField); err != nil {
		resp.Diagnostics.AddError("Failed to parse repository workflow state ID", err.Error())
	}
}

func (r *GiteaRepositoryActionsWorkflowStateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	owner, repo, workflowID, err := parseThreePartID(req.ID, repositoryOwnerField, repositoryNameField, workflowIDField)
	if err != nil {
		resp.Diagnostics.AddError("Failed to import repository workflow state", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(repositoryOwnerField), owner)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(repositoryNameField), repo)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(workflowIDField), workflowID)...)
}

func (r *GiteaRepositoryActionsWorkflowStateResource) setRepositoryWorkflowState(_ context.Context, data *GiteaRepositoryActionsWorkflowStateResourceModel) error {
	if err := requireVersion(r.client, ">= 1.25.0", "repository actions workflow state"); err != nil {
		return err
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	workflowID := data.WorkflowID.ValueString()

	if data.Enabled.ValueBool() {
		_, err := r.client.EnableRepoActionWorkflow(owner, repo, workflowID)
		return err
	}

	_, err := r.client.DisableRepoActionWorkflow(owner, repo, workflowID)

	return err
}

func (r *GiteaRepositoryActionsWorkflowStateResource) readModel(_ context.Context, data *GiteaRepositoryActionsWorkflowStateResourceModel) error {
	if err := requireVersion(r.client, ">= 1.25.0", "repository actions workflow state"); err != nil {
		return err
	}

	owner, repo, workflowID, err := parseThreePartID(data.ID.ValueString(), repositoryOwnerField, repositoryNameField, workflowIDField)
	if err != nil {
		return err
	}

	workflow, resp, err := r.client.GetRepoActionWorkflow(owner, repo, workflowID)
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return errNotFound
		}

		return err
	}

	data.RepositoryOwner = types.StringValue(owner)
	data.Repository = types.StringValue(repo)
	data.WorkflowID = types.StringValue(workflowID)
	data.Enabled = types.BoolValue(workflow.State != "disabled")
	data.Name = types.StringValue(workflow.Name)
	data.Path = types.StringValue(workflow.Path)
	data.State = types.StringValue(workflow.State)
	data.CreatedAt = types.StringValue(timeToString(workflow.CreatedAt))
	data.UpdatedAt = types.StringValue(timeToString(workflow.UpdatedAt))

	return nil
}
