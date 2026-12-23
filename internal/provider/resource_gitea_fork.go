package provider

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &GiteaForkResource{}
	_ resource.ResourceWithImportState = &GiteaForkResource{}
)

func NewGiteaForkResource() resource.Resource {
	return &GiteaForkResource{}
}

type GiteaForkResource struct {
	client *gitea.Client
}

type GiteaForkResourceModel struct {
	ID           types.String `tfsdk:"id"`
	Owner        types.String `tfsdk:"owner"`
	Repo         types.String `tfsdk:"repo"`
	Organization types.String `tfsdk:"organization"`
}

func (r *GiteaForkResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_fork"
}

func (r *GiteaForkResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_fork` manages a repository fork to the current user or an organization.\n" +
			"Forking a repository to a dedicated user is currently unsupported.\n" +
			"Creating a fork using this resource without an organization will create the fork in the executor's name.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The fork ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"owner": schema.StringAttribute{
				Required:    true,
				Description: "The owner or owning organization of the repository to fork.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"repo": schema.StringAttribute{
				Required:    true,
				Description: "The name of the repository to fork.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"organization": schema.StringAttribute{
				Optional:    true,
				Description: "The organization that owns the forked repo.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *GiteaForkResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaForkResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaForkResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var opts gitea.CreateForkOption

	if org := data.Organization.ValueString(); org != "" {
		opts.Organization = &org
	}

	repo, _, err := r.client.CreateFork(data.Owner.ValueString(), data.Repo.ValueString(), opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create fork", err.Error())
		return
	}

	resp.Diagnostics.Append(setForkResourceData(ctx, repo, r.client, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaForkResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaForkResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse fork ID", err.Error())
		return
	}

	repo, respGet, err := r.client.GetRepoByID(id)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read fork", err.Error())
		return
	}

	resp.Diagnostics.Append(setForkResourceData(ctx, repo, r.client, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaForkResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaForkResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaForkResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaForkResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse fork ID", err.Error())
		return
	}

	repo, respGet, err := r.client.GetRepoByID(id)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			return
		}
		resp.Diagnostics.AddError("Failed to read fork", err.Error())
		return
	}

	respDelete, err := r.client.DeleteRepo(repo.Owner.UserName, repo.Name)
	if err != nil && (respDelete == nil || respDelete.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Failed to delete fork", err.Error())
	}
}

func (r *GiteaForkResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func setForkResourceData(ctx context.Context, repo *gitea.Repository, client *gitea.Client, data *GiteaForkResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	data.ID = types.StringValue(fmt.Sprintf("%d", repo.ID))

	owner := data.Owner.ValueString()
	name := data.Repo.ValueString()

	if repo.Parent != nil {
		if repo.Parent.Owner != nil {
			owner = repo.Parent.Owner.UserName
		}
		name = repo.Parent.Name
	}

	data.Owner = types.StringValue(owner)
	data.Repo = types.StringValue(name)

	organization := ""
	if repo.Owner != nil {
		_, respGet, orgErr := client.GetOrg(repo.Owner.UserName)
		if orgErr != nil && (respGet == nil || respGet.StatusCode != http.StatusNotFound) {
			diags.AddError("Failed to read fork organization", orgErr.Error())
			return diags
		}
		if orgErr == nil {
			organization = repo.Owner.UserName
		}
	}
	data.Organization = types.StringValue(organization)

	return diags
}
