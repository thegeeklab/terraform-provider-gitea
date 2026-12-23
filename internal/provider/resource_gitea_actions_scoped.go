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

func configureScopedResource(req resource.ConfigureRequest, resp *resource.ConfigureResponse) *gitea.Client {
	if req.ProviderData == nil {
		return nil
	}

	client, ok := req.ProviderData.(*gitea.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *gitea.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return nil
	}

	return client
}

var (
	_ resource.Resource                = &GiteaOrgActionsVariableResource{}
	_ resource.ResourceWithImportState = &GiteaOrgActionsVariableResource{}
)

func NewGiteaOrgActionsVariableResource() resource.Resource {
	return &GiteaOrgActionsVariableResource{}
}

type GiteaOrgActionsVariableResource struct {
	client *gitea.Client
}

type GiteaOrgActionsVariableResourceModel struct {
	ID           types.String `tfsdk:"id"`
	Org          types.String `tfsdk:"org"`
	VariableName types.String `tfsdk:"variable_name"`
	Value        types.String `tfsdk:"value"`
	Description  types.String `tfsdk:"description"`
}

func (r *GiteaOrgActionsVariableResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_org_actions_variable"
}

func (r *GiteaOrgActionsVariableResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_org_actions_variable` manages an organization-scoped Actions variable.\n\n" +
			"Import expects the resource ID in the form `org:variable_name`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"org": schema.StringAttribute{
				Required:    true,
				Description: "The organization owning the Actions variable.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"variable_name": schema.StringAttribute{
				Required:    true,
				Description: "The Actions variable name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				Required:    true,
				Description: "The Actions variable value.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The Actions variable description.",
			},
		},
	}
}

func (r *GiteaOrgActionsVariableResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureScopedResource(req, resp)
}

func (r *GiteaOrgActionsVariableResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaOrgActionsVariableResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	org := strings.ToLower(data.Org.ValueString())
	name := data.VariableName.ValueString()

	_, err := r.client.CreateOrgActionVariable(org, name, gitea.CreateActionVariableOption{
		Value:       data.Value.ValueString(),
		Description: data.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create organisation Actions variable", err.Error())
		return
	}

	data.ID = types.StringValue(buildTwoPartID(org, name))

	if err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read organisation Actions variable", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOrgActionsVariableResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaOrgActionsVariableResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.readModel(ctx, &data); err != nil {
		if errors.Is(err, errNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read organisation Actions variable", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOrgActionsVariableResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaOrgActionsVariableResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	org := strings.ToLower(data.Org.ValueString())
	name := data.VariableName.ValueString()

	_, err := r.client.UpdateOrgActionVariable(org, name, gitea.UpdateActionVariableOption{
		Name:        name,
		Value:       data.Value.ValueString(),
		Description: data.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to update organisation Actions variable", err.Error())
		return
	}

	if err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read organisation Actions variable", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOrgActionsVariableResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaOrgActionsVariableResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	org, name, err := parseTwoPartID(data.ID.ValueString(), "org", "variable_name")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse organisation Actions variable ID", err.Error())
		return
	}

	if _, err := r.client.DeleteOrgActionVariable(org, name); err != nil {
		resp.Diagnostics.AddError("Failed to delete organisation Actions variable", err.Error())
	}
}

func (r *GiteaOrgActionsVariableResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *GiteaOrgActionsVariableResource) readModel(ctx context.Context, data *GiteaOrgActionsVariableResourceModel) error {
	org, name, err := parseTwoPartID(data.ID.ValueString(), "org", "variable_name")
	if err != nil {
		return err
	}

	variable, resp, err := r.client.GetOrgActionVariable(org, name)
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return errNotFound
		}

		return err
	}

	data.Org = types.StringValue(org)
	data.VariableName = types.StringValue(variable.Name)
	data.Value = types.StringValue(variable.Data)
	data.Description = types.StringValue(variable.Description)

	return nil
}

var (
	_ resource.Resource                = &GiteaOrgActionsSecretResource{}
	_ resource.ResourceWithImportState = &GiteaOrgActionsSecretResource{}
)

func NewGiteaOrgActionsSecretResource() resource.Resource {
	return &GiteaOrgActionsSecretResource{}
}

type GiteaOrgActionsSecretResource struct {
	client *gitea.Client
}

type GiteaOrgActionsSecretResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Org         types.String `tfsdk:"org"`
	SecretName  types.String `tfsdk:"secret_name"`
	SecretValue types.String `tfsdk:"secret_value"`
	Description types.String `tfsdk:"description"`
	CreatedAt   types.String `tfsdk:"created_at"`
}

func (r *GiteaOrgActionsSecretResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_org_actions_secret"
}

func (r *GiteaOrgActionsSecretResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_org_actions_secret` manages an organization-scoped Actions secret.\n\n" +
			"Import expects the resource ID in the form `org:secret_name`.\n" +
			"Because Gitea does not return secret values, `secret_value` must still be configured when importing.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"org": schema.StringAttribute{
				Required:    true,
				Description: "The organization owning the Actions secret.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"secret_name": schema.StringAttribute{
				Required:    true,
				Description: "The Actions secret name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"secret_value": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "The Actions secret value.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The Actions secret description.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The Actions secret creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *GiteaOrgActionsSecretResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureScopedResource(req, resp)
}

func (r *GiteaOrgActionsSecretResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaOrgActionsSecretResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	org := strings.ToLower(data.Org.ValueString())
	name := data.SecretName.ValueString()

	_, err := r.client.CreateOrgActionSecret(org, name, gitea.CreateOrUpdateSecretOption{
		Data:        data.SecretValue.ValueString(),
		Description: data.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create organisation Actions secret", err.Error())
		return
	}

	data.ID = types.StringValue(buildTwoPartID(org, name))

	if err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read organisation Actions secret", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOrgActionsSecretResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaOrgActionsSecretResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.readModel(ctx, &data); err != nil {
		if errors.Is(err, errNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read organisation Actions secret", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOrgActionsSecretResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaOrgActionsSecretResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	org := strings.ToLower(data.Org.ValueString())
	name := data.SecretName.ValueString()

	_, err := r.client.CreateOrgActionSecret(org, name, gitea.CreateOrUpdateSecretOption{
		Data:        data.SecretValue.ValueString(),
		Description: data.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to update organisation Actions secret", err.Error())
		return
	}

	if err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read organisation Actions secret", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOrgActionsSecretResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaOrgActionsSecretResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	org, name, err := parseTwoPartID(data.ID.ValueString(), "org", "secret_name")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse organisation Actions secret ID", err.Error())
		return
	}

	if _, err := r.client.DeleteOrgActionSecret(org, name); err != nil {
		resp.Diagnostics.AddError("Failed to delete organisation Actions secret", err.Error())
	}
}

func (r *GiteaOrgActionsSecretResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *GiteaOrgActionsSecretResource) readModel(ctx context.Context, data *GiteaOrgActionsSecretResourceModel) error {
	org, secretName, err := parseTwoPartID(data.ID.ValueString(), "org", "secret_name")
	if err != nil {
		return err
	}

	secrets, err := collectPaginated(func(page int) ([]*gitea.Secret, error) {
		items, _, callErr := r.client.ListOrgActionSecret(org, gitea.ListOrgActionSecretOption{
			ListOptions: gitea.ListOptions{Page: page, PageSize: 100},
		})
		return items, callErr
	})
	if err != nil {
		return err
	}

	var secret *gitea.Secret

	for _, item := range secrets {
		if item != nil && item.Name == secretName {
			secret = item
			break
		}
	}

	if secret == nil {
		return errNotFound
	}

	data.Org = types.StringValue(org)
	data.SecretName = types.StringValue(secret.Name)
	data.Description = types.StringValue(secret.Description)
	data.CreatedAt = types.StringValue(timeToString(secret.Created))

	return nil
}

var (
	_ resource.Resource                = &GiteaUserActionsVariableResource{}
	_ resource.ResourceWithImportState = &GiteaUserActionsVariableResource{}
)

func NewGiteaUserActionsVariableResource() resource.Resource {
	return &GiteaUserActionsVariableResource{}
}

type GiteaUserActionsVariableResource struct {
	client *gitea.Client
}

type GiteaUserActionsVariableResourceModel struct {
	ID           types.String `tfsdk:"id"`
	VariableName types.String `tfsdk:"variable_name"`
	Value        types.String `tfsdk:"value"`
	Description  types.String `tfsdk:"description"`
}

func (r *GiteaUserActionsVariableResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_actions_variable"
}

func (r *GiteaUserActionsVariableResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_user_actions_variable` manages a user-scoped Actions variable.\n\n" +
			"Import expects the resource ID in the form `variable_name`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"variable_name": schema.StringAttribute{
				Required:    true,
				Description: "The user-scoped Actions variable name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				Required:    true,
				Description: "The user-scoped Actions variable value.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The user-scoped Actions variable description.",
			},
		},
	}
}

func (r *GiteaUserActionsVariableResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureScopedResource(req, resp)
}

func (r *GiteaUserActionsVariableResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaUserActionsVariableResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.VariableName.ValueString()

	_, err := r.client.CreateUserActionVariable(name, gitea.CreateActionVariableOption{
		Value:       data.Value.ValueString(),
		Description: data.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create user Actions variable", err.Error())
		return
	}

	data.ID = types.StringValue(name)

	if err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read user Actions variable", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaUserActionsVariableResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaUserActionsVariableResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.readModel(ctx, &data); err != nil {
		if errors.Is(err, errNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read user Actions variable", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaUserActionsVariableResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaUserActionsVariableResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.VariableName.ValueString()

	_, err := r.client.UpdateUserActionVariable(name, gitea.UpdateActionVariableOption{
		Name:        name,
		Value:       data.Value.ValueString(),
		Description: data.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to update user Actions variable", err.Error())
		return
	}

	if err := r.readModel(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read user Actions variable", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaUserActionsVariableResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaUserActionsVariableResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.DeleteUserActionVariable(data.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to delete user Actions variable", err.Error())
	}
}

func (r *GiteaUserActionsVariableResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *GiteaUserActionsVariableResource) readModel(ctx context.Context, data *GiteaUserActionsVariableResourceModel) error {
	variable, resp, err := r.client.GetUserActionVariable(data.ID.ValueString())
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return errNotFound
		}

		return err
	}

	data.VariableName = types.StringValue(variable.Name)
	data.Value = types.StringValue(variable.Data)
	data.Description = types.StringValue(variable.Description)

	return nil
}

var _ resource.Resource = &GiteaUserActionsSecretResource{}

func NewGiteaUserActionsSecretResource() resource.Resource {
	return &GiteaUserActionsSecretResource{}
}

type GiteaUserActionsSecretResource struct {
	client *gitea.Client
}

type GiteaUserActionsSecretResourceModel struct {
	ID          types.String `tfsdk:"id"`
	SecretName  types.String `tfsdk:"secret_name"`
	SecretValue types.String `tfsdk:"secret_value"`
	Description types.String `tfsdk:"description"`
}

func (r *GiteaUserActionsSecretResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_actions_secret"
}

func (r *GiteaUserActionsSecretResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_user_actions_secret` manages a user-scoped Actions secret.\n\n" +
			"This resource is write-only because the Gitea API does not expose a read/list endpoint for user-scoped Actions secrets.\n" +
			"Import is intentionally unsupported.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"secret_name": schema.StringAttribute{
				Required:    true,
				Description: "The user-scoped Actions secret name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"secret_value": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "The user-scoped Actions secret value.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The user-scoped Actions secret description.",
			},
		},
	}
}

func (r *GiteaUserActionsSecretResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureScopedResource(req, resp)
}

func (r *GiteaUserActionsSecretResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaUserActionsSecretResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.SecretName.ValueString()

	_, err := r.client.CreateUserActionSecret(name, gitea.CreateOrUpdateSecretOption{
		Data:        data.SecretValue.ValueString(),
		Description: data.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create user Actions secret", err.Error())
		return
	}

	data.ID = types.StringValue(name)

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaUserActionsSecretResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaUserActionsSecretResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaUserActionsSecretResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaUserActionsSecretResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.SecretName.ValueString()

	_, err := r.client.CreateUserActionSecret(name, gitea.CreateOrUpdateSecretOption{
		Data:        data.SecretValue.ValueString(),
		Description: data.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to update user Actions secret", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaUserActionsSecretResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaUserActionsSecretResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.DeleteUserActionSecret(data.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to delete user Actions secret", err.Error())
	}
}
