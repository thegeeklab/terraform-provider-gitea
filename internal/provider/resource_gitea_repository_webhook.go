package provider

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &GiteaRepositoryWebhookResource{}
	_ resource.ResourceWithImportState = &GiteaRepositoryWebhookResource{}
)

func NewGiteaRepositoryWebhookResource() resource.Resource {
	return &GiteaRepositoryWebhookResource{}
}

type GiteaRepositoryWebhookResource struct {
	client *gitea.Client
}

type GiteaRepositoryWebhookResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Username            types.String `tfsdk:"username"`
	Name                types.String `tfsdk:"name"`
	Type                types.String `tfsdk:"type"`
	URL                 types.String `tfsdk:"url"`
	ContentType         types.String `tfsdk:"content_type"`
	Secret              types.String `tfsdk:"secret"`
	AuthorizationHeader types.String `tfsdk:"authorization_header"`
	Events              types.List   `tfsdk:"events"`
	BranchFilter        types.String `tfsdk:"branch_filter"`
	Active              types.Bool   `tfsdk:"active"`
	CreatedAt           types.String `tfsdk:"created_at"`
	Channel             types.String `tfsdk:"channel"`
	SlackUsername       types.String `tfsdk:"slack_username"`
	IconURL             types.String `tfsdk:"icon_url"`
	Color               types.String `tfsdk:"color"`
	HTTPMethod          types.String `tfsdk:"http_method"`
	Config              types.Map    `tfsdk:"config"`
}

func (r *GiteaRepositoryWebhookResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_webhook"
}

func (r *GiteaRepositoryWebhookResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This resource allows you to create and manage webhooks for repositories.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The webhook ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "The webhook type, e.g. `gitea`, `gogs`, `slack`, `discord`, `dingtalk`, `msteams`, `telegram`, `feishu`, `matrix`, `wechatwork`, `packagist`.",
			},
			"url": schema.StringAttribute{
				Optional:    true,
				Description: "The target URL of the webhook.",
			},
			"content_type": schema.StringAttribute{
				Optional:    true,
				Description: "The content type of the payload. It can be `json` or `form`.",
				Validators: []validator.String{
					stringvalidator.OneOf("json", "form"),
				},
			},
			"secret": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The webhook secret.",
			},
			"authorization_header": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The webhook authorization header.",
			},
			"events": schema.ListAttribute{
				ElementType: types.StringType,
				Required:    true,
				Description: "A list of events that will trigger the webhook, e.g. `[\"push\"]`.",
			},
			"branch_filter": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("*"),
				Description: "The branch filter for the webhook, e.g. `\"*\"`.",
			},
			"active": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the webhook is active.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The webhook creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"channel": schema.StringAttribute{
				Optional:    true,
				Description: "The channel name for Slack webhooks (e.g. `#general` or `@username`).",
			},
			"slack_username": schema.StringAttribute{
				Optional:    true,
				Description: "The bot username for Slack webhooks.",
			},
			"icon_url": schema.StringAttribute{
				Optional:    true,
				Description: "The icon URL for Slack or Discord webhooks.",
			},
			"color": schema.StringAttribute{
				Optional:    true,
				Description: "The hex color code for Slack webhooks (e.g. `#ff0000`).",
			},
			"http_method": schema.StringAttribute{
				Optional:    true,
				Description: "The HTTP method used for the webhook.",
			},
			"config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Additional key-value configuration options for webhooks.",
			},
		},
	}
}

func (r *GiteaRepositoryWebhookResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaRepositoryWebhookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaRepositoryWebhookResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hookOption := gitea.CreateHookOption{
		Type:                gitea.HookType(data.Type.ValueString()),
		Config:              buildWebhookConfigMap(ctx, data),
		Events:              listToStringSlice(ctx, data.Events),
		BranchFilter:        data.BranchFilter.ValueString(),
		Active:              data.Active.ValueBool(),
		AuthorizationHeader: data.AuthorizationHeader.ValueString(),
	}

	hook, _, err := r.client.CreateRepoHook(data.Username.ValueString(), data.Name.ValueString(), hookOption)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create repository webhook", err.Error())
		return
	}

	setRepositoryWebhookData(ctx, hook, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryWebhookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaRepositoryWebhookResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse webhook ID", err.Error())
		return
	}

	hook, respGet, err := r.client.GetRepoHook(data.Username.ValueString(), data.Name.ValueString(), id)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read repository webhook", err.Error())
		return
	}

	setRepositoryWebhookData(ctx, hook, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryWebhookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaRepositoryWebhookResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse webhook ID", err.Error())
		return
	}

	active := data.Active.ValueBool()

	hookOption := gitea.EditHookOption{
		Config:              buildWebhookConfigMap(ctx, data),
		Events:              listToStringSlice(ctx, data.Events),
		BranchFilter:        data.BranchFilter.ValueString(),
		Active:              &active,
		AuthorizationHeader: data.AuthorizationHeader.ValueString(),
	}

	if _, err := r.client.EditRepoHook(data.Username.ValueString(), data.Name.ValueString(), id, hookOption); err != nil {
		resp.Diagnostics.AddError("Failed to update repository webhook", err.Error())
		return
	}

	hook, _, err := r.client.GetRepoHook(data.Username.ValueString(), data.Name.ValueString(), id)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository webhook", err.Error())
		return
	}

	setRepositoryWebhookData(ctx, hook, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryWebhookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaRepositoryWebhookResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse webhook ID", err.Error())
		return
	}

	if _, err := r.client.DeleteRepoHook(data.Username.ValueString(), data.Name.ValueString(), id); err != nil {
		resp.Diagnostics.AddError("Failed to delete repository webhook", err.Error())
	}
}

func (r *GiteaRepositoryWebhookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 3 {
		resp.Diagnostics.AddError(
			"Failed to import repository webhook",
			fmt.Sprintf("unexpected ID format (%q), expected <username>/<repo>/<webhook_id>", req.ID),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("username"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[2])...)
}

func buildWebhookConfigMap(ctx context.Context, data GiteaRepositoryWebhookResourceModel) map[string]string {
	config := make(map[string]string)

	if !data.Config.IsNull() && !data.Config.IsUnknown() {
		for key, val := range data.Config.Elements() {
			if strVal, ok := val.(types.String); ok {
				config[key] = strVal.ValueString()
			}
		}
	}

	if v := data.URL.ValueString(); v != "" {
		config["url"] = v
	}
	if v := data.ContentType.ValueString(); v != "" {
		config["content_type"] = v
	} else {
		t := strings.ToLower(data.Type.ValueString())
		if (t == "gitea" || t == "gogs") && config["content_type"] == "" {
			config["content_type"] = "json"
		}
	}
	if v := data.Secret.ValueString(); v != "" {
		config["secret"] = v
	}
	if v := data.HTTPMethod.ValueString(); v != "" {
		config["http_method"] = v
	}
	if v := data.Channel.ValueString(); v != "" {
		config["channel"] = v
	}
	if v := data.SlackUsername.ValueString(); v != "" {
		config["username"] = v
	}
	if v := data.IconURL.ValueString(); v != "" {
		config["icon_url"] = v
	}
	if v := data.Color.ValueString(); v != "" {
		config["color"] = v
	}

	return config
}

func setRepositoryWebhookData(ctx context.Context, hook *gitea.Hook, data *GiteaRepositoryWebhookResourceModel) {
	data.ID = types.StringValue(strconv.FormatInt(hook.ID, 10))
	data.Type = types.StringValue(hook.Type)
	data.URL = types.StringValue(hookConfigValue(hook, "url"))
	data.ContentType = types.StringValue(hookConfigValue(hook, "content_type"))

	secret := hookConfigValue(hook, "secret")
	if secret == "" {
		secret = data.Secret.ValueString()
	}
	if secret != "" {
		data.Secret = types.StringValue(secret)
	}

	data.Events = stringSliceToListValue(ctx, hook.Events)
	data.BranchFilter = types.StringValue(hook.BranchFilter)
	data.Active = types.BoolValue(hook.Active)
	data.CreatedAt = types.StringValue(timeToString(hook.Created))
	data.AuthorizationHeader = types.StringValue(hook.AuthorizationHeader)

	if v := hookConfigValue(hook, "http_method"); v != "" {
		data.HTTPMethod = types.StringValue(v)
	}
	if v := hookConfigValue(hook, "channel"); v != "" {
		data.Channel = types.StringValue(v)
	}
	if v := hookConfigValue(hook, "username"); v != "" {
		data.SlackUsername = types.StringValue(v)
	}
	if v := hookConfigValue(hook, "icon_url"); v != "" {
		data.IconURL = types.StringValue(v)
	}
	if v := hookConfigValue(hook, "color"); v != "" {
		data.Color = types.StringValue(v)
	}

	if hook.Config != nil {
		if m, diags := types.MapValueFrom(ctx, types.StringType, webhookConfigWithoutSecret(hook.Config)); !diags.HasError() {
			data.Config = m
		}
	}
}

func hookConfigValue(hook *gitea.Hook, key string) string {
	if hook == nil || hook.Config == nil {
		return ""
	}

	return hook.Config[key]
}

func webhookConfigWithoutSecret(config map[string]string) map[string]string {
	filtered := make(map[string]string, len(config))
	for k, v := range config {
		if k != "secret" {
			filtered[k] = v
		}
	}

	return filtered
}
