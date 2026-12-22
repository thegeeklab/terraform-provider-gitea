package provider

import (
	"context"
	"errors"
	"fmt"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var errOauth2AppNotFound = errors.New("oauth app not found")

var (
	_ resource.Resource                = &GiteaOauthAppResource{}
	_ resource.ResourceWithImportState = &GiteaOauthAppResource{}
)

func NewGiteaOauthAppResource() resource.Resource {
	return &GiteaOauthAppResource{}
}

type GiteaOauthAppResource struct {
	client *gitea.Client
}

type GiteaOauthAppResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	ConfidentialClient types.Bool   `tfsdk:"confidential_client"`
	RedirectURIs       types.Set    `tfsdk:"redirect_uris"`
	ClientID           types.String `tfsdk:"client_id"`
	ClientSecret       types.String `tfsdk:"client_secret"`
}

func (r *GiteaOauthAppResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_oauth2_app"
}

func (r *GiteaOauthAppResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages [Gitea OAuth2 application](https://docs.gitea.com/development/oauth2-provider/) resources.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The OAuth2 application ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The OAuth2 application name.",
			},
			"redirect_uris": schema.SetAttribute{
				ElementType: types.StringType,
				Required:    true,
				Description: "The accepted redirect URIs.",
			},
			"confidential_client": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether the client is confidential. If set to `false`, it will be a public client (PKCE will be required).",
			},
			"client_id": schema.StringAttribute{
				Computed:    true,
				Description: "The OAuth2 application client ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"client_secret": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The OAuth2 application client secret.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *GiteaOauthAppResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaOauthAppResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaOauthAppResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := gitea.CreateOauth2Option{
		Name:               data.Name.ValueString(),
		ConfidentialClient: data.ConfidentialClient.ValueBool(),
		RedirectURIs:       setToStringSlice(ctx, data.RedirectURIs),
	}

	oauth2, _, err := r.client.CreateOauth2(opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create OAuth2 application", err.Error())
		return
	}

	setOAuth2ResourceData(ctx, oauth2, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOauthAppResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaOauthAppResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	app, err := searchOauth2AppByClientID(r.client, data.ID.ValueString())
	if err != nil {
		if errors.Is(err, errOauth2AppNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read OAuth2 application", err.Error())
		return
	}

	setOAuth2ResourceData(ctx, app, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOauthAppResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaOauthAppResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	app, err := searchOauth2AppByClientID(r.client, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read OAuth2 application", err.Error())
		return
	}

	opts := gitea.CreateOauth2Option{
		Name:               data.Name.ValueString(),
		ConfidentialClient: data.ConfidentialClient.ValueBool(),
		RedirectURIs:       setToStringSlice(ctx, data.RedirectURIs),
	}

	oauth2, _, err := r.client.UpdateOauth2(app.ID, opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update OAuth2 application", err.Error())
		return
	}

	setOAuth2ResourceData(ctx, oauth2, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOauthAppResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaOauthAppResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	app, err := searchOauth2AppByClientID(r.client, data.ID.ValueString())
	if err != nil {
		if errors.Is(err, errOauth2AppNotFound) {
			return
		}
		resp.Diagnostics.AddError("Failed to read OAuth2 application", err.Error())
		return
	}

	if _, err := r.client.DeleteOauth2(app.ID); err != nil {
		resp.Diagnostics.AddError("Failed to delete OAuth2 application", err.Error())
	}
}

func (r *GiteaOauthAppResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func searchOauth2AppByClientID(c *gitea.Client, id string) (*gitea.Oauth2, error) {
	for page := 1; page <= maxPaginatedPages; page++ {
		apps, _, err := c.ListOauth2(gitea.ListOauth2Option{
			ListOptions: gitea.ListOptions{
				Page:     page,
				PageSize: 50,
			},
		})
		if err != nil {
			return nil, err
		}

		if len(apps) == 0 {
			return nil, errOauth2AppNotFound
		}

		for _, app := range apps {
			if app.ClientID == id {
				return app, nil
			}
		}
	}

	return nil, errOauth2AppNotFound
}

func setOAuth2ResourceData(ctx context.Context, app *gitea.Oauth2, data *GiteaOauthAppResourceModel) {
	data.ID = types.StringValue(app.ClientID)
	data.Name = types.StringValue(app.Name)
	data.ConfidentialClient = types.BoolValue(app.ConfidentialClient)
	data.RedirectURIs = stringSliceToSetValue(ctx, app.RedirectURIs)
	data.ClientID = types.StringValue(app.ClientID)

	if app.ClientSecret != "" {
		// Gitea API only reports client secrets if the resource is newly created
		data.ClientSecret = types.StringValue(app.ClientSecret)
	}
}
