package provider

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &GiteaUserResource{}
	_ resource.ResourceWithImportState = &GiteaUserResource{}
)

func NewGiteaUserResource() resource.Resource {
	return &GiteaUserResource{}
}

type GiteaUserResource struct {
	client *gitea.Client
}

type GiteaUserResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Username            types.String `tfsdk:"username"`
	LoginName           types.String `tfsdk:"login_name"`
	Email               types.String `tfsdk:"email"`
	FullName            types.String `tfsdk:"full_name"`
	Password            types.String `tfsdk:"password"`
	MustChangePassword  types.Bool   `tfsdk:"must_change_password"`
	SendNotification    types.Bool   `tfsdk:"send_notification"`
	Visibility          types.String `tfsdk:"visibility"`
	Description         types.String `tfsdk:"description"`
	Location            types.String `tfsdk:"location"`
	Active              types.Bool   `tfsdk:"active"`
	Admin               types.Bool   `tfsdk:"admin"`
	AllowGitHook        types.Bool   `tfsdk:"allow_git_hook"`
	AllowLocalImport    types.Bool   `tfsdk:"allow_import_local"`
	MaxRepoCreation     types.Int64  `tfsdk:"max_repo_creation"`
	ProhibitLogin       types.Bool   `tfsdk:"prohibit_login"`
	AllowCreateOrgs     types.Bool   `tfsdk:"allow_create_organization"`
	Restricted          types.Bool   `tfsdk:"restricted"`
	ForcePasswordChange types.Bool   `tfsdk:"force_password_change"`
}

func (r *GiteaUserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (r *GiteaUserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_user` manages a native Gitea user.\n\n" +
			"If you are using OIDC or other kinds of authentication mechanisms you can still try to manage " +
			"SSH keys or other resources this way.\n\n" +
			"Import requires `password` to remain configured because Gitea does not return passwords.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The user ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The username of the user to be created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"login_name": schema.StringAttribute{
				Required:    true,
				Description: "The login name can differ from the username.",
			},
			"email": schema.StringAttribute{
				Required:    true,
				Description: "The email address of the user.",
			},
			"full_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The full name of the user.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"password": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "The password to be set for the user.",
			},
			"must_change_password": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the user should change the password after the first login.",
			},
			"send_notification": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether to send a notification about the user creation to the defined `email`.",
			},
			"visibility": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("public"),
				Description: "The visibility of the user. Can be `public`, `limited` or `private`.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(gitea.VisibleTypePublic),
						string(gitea.VisibleTypeLimited),
						string(gitea.VisibleTypePrivate),
					),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "A description of the user.",
			},
			"location": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "The location of the user.",
			},
			"active": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether this user should be active.",
			},
			"admin": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether this user should be an administrator.",
			},
			"allow_git_hook": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the user is allowed to create Git hooks.",
			},
			"allow_import_local": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the user is allowed to import local repositories.",
			},
			"max_repo_creation": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(-1),
				Description: "The maximum number of repositories the user can create.",
			},
			"prohibit_login": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether the user is prohibited from logging in (bot user).",
			},
			"allow_create_organization": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the user is allowed to create organizations.",
			},
			"restricted": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether the user is restricted.",
			},
			"force_password_change": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether the user-defined password should be overwritten.",
			},
		},
	}
}

func (r *GiteaUserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaUserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaUserResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.createUser(&data); err != nil {
		resp.Diagnostics.AddError("Failed to create user", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaUserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaUserResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse user ID", err.Error())
		return
	}

	user, respGet, err := r.client.GetUserByID(id)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read user", err.Error())
		return
	}

	setUserResourceData(user, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaUserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaUserResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse user ID", err.Error())
		return
	}

	_, respGet, err := r.client.GetUserByID(id)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			if err := r.createUser(&data); err != nil {
				resp.Diagnostics.AddError("Failed to create user", err.Error())
				return
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
			return
		}
		resp.Diagnostics.AddError("Failed to read user", err.Error())
		return
	}

	if err := r.updateUser(&data); err != nil {
		resp.Diagnostics.AddError("Failed to update user", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaUserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaUserResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respDelete, err := r.client.AdminDeleteUser(data.Username.ValueString())
	if err != nil && (respDelete == nil || respDelete.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Failed to delete user", err.Error())
	}
}

func (r *GiteaUserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *GiteaUserResource) createUser(data *GiteaUserResourceModel) error {
	visibility := gitea.VisibleType(data.Visibility.ValueString())
	changePassword := data.MustChangePassword.ValueBool()

	opts := gitea.CreateUserOption{
		SourceID:           0,
		LoginName:          data.LoginName.ValueString(),
		Username:           data.Username.ValueString(),
		FullName:           data.FullName.ValueString(),
		Email:              data.Email.ValueString(),
		Password:           data.Password.ValueString(),
		MustChangePassword: &changePassword,
		SendNotify:         data.SendNotification.ValueBool(),
		Visibility:         &visibility,
	}

	user, _, err := r.client.AdminCreateUser(opts)
	if err != nil {
		return err
	}

	data.ID = types.StringValue(fmt.Sprintf("%d", user.ID))

	return r.updateUser(data)
}

func (r *GiteaUserResource) updateUser(data *GiteaUserResourceModel) error {
	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		return err
	}

	mail := data.Email.ValueString()
	fullName := data.FullName.ValueString()
	description := data.Description.ValueString()
	changePassword := data.MustChangePassword.ValueBool()
	location := data.Location.ValueString()
	active := data.Active.ValueBool()
	admin := data.Admin.ValueBool()
	allowHook := data.AllowGitHook.ValueBool()
	allowImport := data.AllowLocalImport.ValueBool()
	maxRepoCreation := int(data.MaxRepoCreation.ValueInt64())
	accessDenied := data.ProhibitLogin.ValueBool()
	allowOrgs := data.AllowCreateOrgs.ValueBool()
	restricted := data.Restricted.ValueBool()
	visibility := gitea.VisibleType(data.Visibility.ValueString())

	opts := gitea.EditUserOption{
		SourceID:                0,
		LoginName:               data.LoginName.ValueString(),
		Email:                   &mail,
		FullName:                &fullName,
		Description:             &description,
		MustChangePassword:      &changePassword,
		Location:                &location,
		Active:                  &active,
		Admin:                   &admin,
		AllowGitHook:            &allowHook,
		AllowImportLocal:        &allowImport,
		MaxRepoCreation:         &maxRepoCreation,
		ProhibitLogin:           &accessDenied,
		AllowCreateOrganization: &allowOrgs,
		Restricted:              &restricted,
		Visibility:              &visibility,
	}

	if data.ForcePasswordChange.ValueBool() {
		opts.Password = data.Password.ValueString()
	}

	if _, err := r.client.AdminEditUser(data.Username.ValueString(), opts); err != nil {
		return err
	}

	user, _, err := r.client.GetUserByID(id)
	if err != nil {
		return err
	}

	setUserResourceData(user, data)

	return nil
}

func setUserResourceData(user *gitea.User, data *GiteaUserResourceModel) {
	data.ID = types.StringValue(fmt.Sprintf("%d", user.ID))
	data.Username = types.StringValue(user.UserName)
	data.Email = types.StringValue(user.Email)
	data.FullName = types.StringValue(user.FullName)
	data.Admin = types.BoolValue(user.IsAdmin)
	data.LoginName = types.StringValue(user.LoginName)
	data.Visibility = types.StringValue(string(user.Visibility))
	data.Description = types.StringValue(user.Description)
	data.Location = types.StringValue(user.Location)
	data.Active = types.BoolValue(user.IsActive)
	data.ProhibitLogin = types.BoolValue(user.ProhibitLogin)
	data.Restricted = types.BoolValue(user.Restricted)
}
