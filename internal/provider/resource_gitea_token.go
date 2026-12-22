package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var errTokenNotFound = errors.New("token not found")

// validScopes contains the valid scopes for tokens as listed
// at https://docs.gitea.com/development/oauth2-provider#scopes
var validScopes = map[string]bool{
	"all":                true,
	"read:activitypub":   true,
	"write:activitypub":  true,
	"read:admin":         true,
	"write:admin":        true,
	"read:issue":         true,
	"write:issue":        true,
	"read:misc":          true,
	"write:misc":         true,
	"read:notification":  true,
	"write:notification": true,
	"read:organization":  true,
	"write:organization": true,
	"read:package":       true,
	"write:package":      true,
	"read:repository":    true,
	"write:repository":   true,
	"read:user":          true,
	"write:user":         true,
}

var (
	_ resource.Resource                = &GiteaTokenResource{}
	_ resource.ResourceWithImportState = &GiteaTokenResource{}
)

func NewGiteaTokenResource() resource.Resource {
	return &GiteaTokenResource{}
}

type GiteaTokenResource struct {
	client *gitea.Client
}

type GiteaTokenResourceModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Token     types.String `tfsdk:"token"`
	LastEight types.String `tfsdk:"last_eight"`
	Scopes    types.Set    `tfsdk:"scopes"`
}

func (r *GiteaTokenResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_token"
}

func (r *GiteaTokenResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_token` manages Gitea access tokens.\n\n" +
			"Due to upstream limitations (see https://gitea.com/gitea/go-sdk/issues/610) this resource\n" +
			"can only be used with username/password provider configuration.\n\n" +
			"WARNING:\n" +
			"Tokens will be stored in the Terraform state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The token ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the access token.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"token": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The actual access token.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"last_eight": schema.StringAttribute{
				Computed:    true,
				Description: "The last eight characters of the token.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"scopes": schema.SetAttribute{
				ElementType: types.StringType,
				Required:    true,
				Description: "The list of scopes for the token.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *GiteaTokenResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaTokenResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaTokenResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	scopes, err := validateTokenScopes(setToStringSlice(ctx, data.Scopes))
	if err != nil {
		resp.Diagnostics.AddError("Invalid token scope", err.Error())
		return
	}

	opts := gitea.CreateAccessTokenOption{
		Name:   data.Name.ValueString(),
		Scopes: scopes,
	}

	token, _, err := r.client.CreateAccessToken(opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create access token", err.Error())
		return
	}

	setTokenResourceData(ctx, token, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTokenResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaTokenResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse access token ID", err.Error())
		return
	}

	token, err := searchTokenByID(r.client, id)
	if err != nil {
		if errors.Is(err, errTokenNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read access token", err.Error())
		return
	}

	setTokenResourceData(ctx, token, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTokenResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaTokenResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTokenResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaTokenResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if id, parseErr := strconv.ParseInt(data.ID.ValueString(), 10, 64); parseErr == nil {
		respDelete, err := r.client.DeleteAccessToken(id)
		if err != nil && (respDelete == nil || respDelete.StatusCode != http.StatusNotFound) {
			resp.Diagnostics.AddError("Failed to delete access token", err.Error())
		}

		return
	}

	respDelete, err := r.client.DeleteAccessToken(data.Name.ValueString())
	if err != nil && (respDelete == nil || respDelete.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Failed to delete access token", err.Error())
	}
}

func (r *GiteaTokenResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func validateTokenScopes(configured []string) ([]gitea.AccessTokenScope, error) {
	scopes := make([]gitea.AccessTokenScope, 0, len(configured))

	for _, s := range configured {
		if validScopes[s] {
			scopes = append(scopes, gitea.AccessTokenScope(s))
		} else {
			return nil, fmt.Errorf("invalid token scope: '%s'", s)
		}
	}

	return scopes, nil
}

func searchTokenByID(c *gitea.Client, id int64) (*gitea.AccessToken, error) {
	for page := 1; page <= maxPaginatedPages; page++ {
		tokens, _, err := c.ListAccessTokens(gitea.ListAccessTokensOptions{
			ListOptions: gitea.ListOptions{
				Page:     page,
				PageSize: 50,
			},
		})
		if err != nil {
			return nil, err
		}

		if len(tokens) == 0 {
			return nil, errTokenNotFound
		}

		for _, token := range tokens {
			if token.ID == id {
				return token, nil
			}
		}
	}

	return nil, errTokenNotFound
}

func setTokenResourceData(ctx context.Context, token *gitea.AccessToken, data *GiteaTokenResourceModel) {
	data.ID = types.StringValue(fmt.Sprintf("%d", token.ID))
	data.Name = types.StringValue(token.Name)
	if token.Token != "" {
		data.Token = types.StringValue(token.Token)
	}
	data.LastEight = types.StringValue(token.TokenLastEight)

	scopes := make([]string, 0, len(token.Scopes))
	for _, scope := range token.Scopes {
		scopes = append(scopes, string(scope))
	}
	data.Scopes = stringSliceToSetValue(ctx, scopes)
}
