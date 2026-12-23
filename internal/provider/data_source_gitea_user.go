package provider

import (
	"context"
	"fmt"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaUserDataSource{}

func NewGiteaUserDataSource() datasource.DataSource {
	return &GiteaUserDataSource{}
}

type GiteaUserDataSource struct {
	client *gitea.Client
}

type GiteaUserDataSourceModel struct {
	ID        types.String `tfsdk:"id"`
	Username  types.String `tfsdk:"username"`
	Email     types.String `tfsdk:"email"`
	FullName  types.String `tfsdk:"full_name"`
	IsAdmin   types.Bool   `tfsdk:"is_admin"`
	Created   types.String `tfsdk:"created"`
	AvatarURL types.String `tfsdk:"avatar_url"`
	LastLogin types.String `tfsdk:"last_login"`
	Language  types.String `tfsdk:"language"`
}

func (d *GiteaUserDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (d *GiteaUserDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Gets a single user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
			},
			"username": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The username of the user to get. If not set, the current user is used.",
			},
			"email": schema.StringAttribute{
				Computed:    true,
				Description: "The email address of the user.",
			},
			"full_name": schema.StringAttribute{
				Computed:    true,
				Description: "The full name of the user.",
			},
			"is_admin": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the user is an administrator.",
			},
			"created": schema.StringAttribute{
				Computed:    true,
				Description: "The creation timestamp.",
			},
			"avatar_url": schema.StringAttribute{
				Computed:    true,
				Description: "The avatar URL of the user.",
			},
			"last_login": schema.StringAttribute{
				Computed:    true,
				Description: "The last login timestamp.",
			},
			"language": schema.StringAttribute{
				Computed:    true,
				Description: "The preferred language of the user.",
			},
		},
	}
}

func (d *GiteaUserDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*gitea.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *gitea.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = client
}

func (d *GiteaUserDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaUserDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var (
		user *gitea.User
		err  error
	)

	if username := data.Username.ValueString(); username != "" {
		user, _, err = d.client.GetUserInfo(username)
	} else {
		user, _, err = d.client.GetMyUserInfo()
	}

	if err != nil {
		resp.Diagnostics.AddError("Failed to read user", err.Error())
		return
	}

	data.ID = types.StringValue(fmt.Sprintf("%d", user.ID))
	data.Username = types.StringValue(user.UserName)
	data.Email = types.StringValue(user.Email)
	data.FullName = types.StringValue(user.FullName)
	data.IsAdmin = types.BoolValue(user.IsAdmin)
	data.Created = types.StringValue(timeToString(user.Created))
	data.AvatarURL = types.StringValue(user.AvatarURL)
	data.LastLogin = types.StringValue(user.LastLogin.String())
	data.Language = types.StringValue(user.Language)

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
