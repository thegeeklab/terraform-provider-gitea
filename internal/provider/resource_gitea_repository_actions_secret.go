package provider

import (
	"context"
	"fmt"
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
	_ resource.Resource                = &GiteaRepositoryActionsSecretResource{}
	_ resource.ResourceWithImportState = &GiteaRepositoryActionsSecretResource{}
)

func NewGiteaRepositoryActionsSecretResource() resource.Resource {
	return &GiteaRepositoryActionsSecretResource{}
}

type GiteaRepositoryActionsSecretResource struct {
	client *gitea.Client
}

type GiteaRepositoryActionsSecretResourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	SecretName      types.String `tfsdk:"secret_name"`
	SecretValue     types.String `tfsdk:"secret_value"`
	CreatedAt       types.String `tfsdk:"created_at"`
}

func (r *GiteaRepositoryActionsSecretResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_actions_secret"
}

func (r *GiteaRepositoryActionsSecretResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_repository_actions_secret` manages a repository Actions secret.\n\n" +
			"Import expects the resource ID in the form `owner:repository:secret_name`.\n" +
			"Because Gitea does not return secret values, `secret_value` must still be configured when importing.",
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
			"secret_name": schema.StringAttribute{
				Required:    true,
				Description: "The secret name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"secret_value": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "The secret value.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *GiteaRepositoryActionsSecretResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaRepositoryActionsSecretResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaRepositoryActionsSecretResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	name := data.SecretName.ValueString()

	if _, err := r.client.CreateRepoActionSecret(owner, repo, name, gitea.CreateOrUpdateSecretOption{
		Data: data.SecretValue.ValueString(),
	}); err != nil {
		resp.Diagnostics.AddError("Failed to create repository Actions secret", err.Error())
		return
	}

	data.ID = types.StringValue(buildThreePartID(owner, repo, name))

	if _, err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read repository Actions secret", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryActionsSecretResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaRepositoryActionsSecretResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	exists, err := r.readModel(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository Actions secret", err.Error())
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryActionsSecretResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaRepositoryActionsSecretResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	name := data.SecretName.ValueString()

	if _, err := r.client.CreateRepoActionSecret(owner, repo, name, gitea.CreateOrUpdateSecretOption{
		Data: data.SecretValue.ValueString(),
	}); err != nil {
		resp.Diagnostics.AddError("Failed to update repository Actions secret", err.Error())
		return
	}

	if _, err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read repository Actions secret", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryActionsSecretResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaRepositoryActionsSecretResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, repo, name, err := parseThreePartID(data.ID.ValueString(), "repository_owner", "repository", "secret_name")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse repository Actions secret ID", err.Error())
		return
	}

	if _, err := r.client.DeleteRepoActionSecret(owner, repo, name); err != nil {
		resp.Diagnostics.AddError("Failed to delete repository Actions secret", err.Error())
	}
}

func (r *GiteaRepositoryActionsSecretResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *GiteaRepositoryActionsSecretResource) readModel(ctx context.Context, data *GiteaRepositoryActionsSecretResourceModel) (bool, error) {
	owner, repo, name, err := parseThreePartID(data.ID.ValueString(), "repository_owner", "repository", "secret_name")
	if err != nil {
		return false, err
	}

	var requestedSecret *gitea.Secret

	secrets, err := collectPaginated(func(page int) ([]*gitea.Secret, error) {
		items, _, callErr := r.client.ListRepoActionSecret(owner, repo, gitea.ListRepoActionSecretOption{
			ListOptions: gitea.ListOptions{Page: page, PageSize: 100},
		})
		return items, callErr
	})
	if err != nil {
		return false, err
	}

	for _, secret := range secrets {
		if secret.Name == name {
			requestedSecret = secret
			break
		}
	}

	if requestedSecret == nil {
		return false, nil
	}

	data.RepositoryOwner = types.StringValue(owner)
	data.Repository = types.StringValue(repo)
	data.SecretName = types.StringValue(name)
	data.CreatedAt = types.StringValue(timeToString(requestedSecret.Created))

	return true, nil
}
