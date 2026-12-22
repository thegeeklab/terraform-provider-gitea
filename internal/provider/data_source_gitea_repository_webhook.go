package provider

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaRepositoryWebhookDataSource{}

func NewGiteaRepositoryWebhookDataSource() datasource.DataSource {
	return &GiteaRepositoryWebhookDataSource{}
}

type GiteaRepositoryWebhookDataSource struct {
	client *gitea.Client
}

type GiteaRepositoryWebhookDataSourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Username            types.String `tfsdk:"username"`
	Name                types.String `tfsdk:"name"`
	Type                types.String `tfsdk:"type"`
	URL                 types.String `tfsdk:"url"`
	ContentType         types.String `tfsdk:"content_type"`
	Secret              types.String `tfsdk:"secret"`
	AuthorizationHeader types.String `tfsdk:"authorization_header"`
	HTTPMethod          types.String `tfsdk:"http_method"`
	Events              types.List   `tfsdk:"events"`
	BranchFilter        types.String `tfsdk:"branch_filter"`
	Active              types.Bool   `tfsdk:"active"`
	CreatedAt           types.String `tfsdk:"created_at"`
	Channel             types.String `tfsdk:"channel"`
	SlackUsername       types.String `tfsdk:"slack_username"`
	IconURL             types.String `tfsdk:"icon_url"`
	Color               types.String `tfsdk:"color"`
	Config              types.Map    `tfsdk:"config"`
}

func (d *GiteaRepositoryWebhookDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_webhook"
}

func (d *GiteaRepositoryWebhookDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches details of a specific repository webhook.",
		Attributes: map[string]schema.Attribute{
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"id": schema.StringAttribute{
				Required:    true,
				Description: "The webhook ID.",
				Validators: []validator.String{
					validateIntegerString{},
				},
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "The webhook type, e.g. `gitea`, `slack`, etc.",
			},
			"url": schema.StringAttribute{
				Computed:    true,
				Description: "The target URL of the webhook.",
			},
			"content_type": schema.StringAttribute{
				Computed:    true,
				Description: "The payload content type (`json` or `form`).",
			},
			"secret": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The webhook secret.",
			},
			"authorization_header": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The webhook authorization header.",
			},
			"http_method": schema.StringAttribute{
				Computed:    true,
				Description: "The HTTP method used for the webhook.",
			},
			"events": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "The list of events that trigger the webhook.",
			},
			"branch_filter": schema.StringAttribute{
				Computed:    true,
				Description: "The branch filter on the webhook.",
			},
			"active": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the webhook is active.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The webhook creation timestamp.",
			},
			"channel": schema.StringAttribute{
				Computed:    true,
				Description: "The channel name for Slack webhooks.",
			},
			"slack_username": schema.StringAttribute{
				Computed:    true,
				Description: "The bot username for Slack webhooks.",
			},
			"icon_url": schema.StringAttribute{
				Computed:    true,
				Description: "The icon URL for Slack or Discord webhooks.",
			},
			"color": schema.StringAttribute{
				Computed:    true,
				Description: "The hex color code for Slack webhooks.",
			},
			"config": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "The key-value configuration map for the webhook.",
			},
		},
	}
}

func (d *GiteaRepositoryWebhookDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaRepositoryWebhookDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepositoryWebhookDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.Username.ValueString())
	repo := strings.ToLower(data.Name.ValueString())
	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read repository webhook", fmt.Sprintf("invalid webhook ID %q: %s", data.ID.ValueString(), err.Error()))
		return
	}

	hook, respGet, err := d.client.GetRepoHook(owner, repo, id)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.Diagnostics.AddError("Failed to read repository webhook", fmt.Sprintf("webhook with id %d not found for repo %s/%s", id, owner, repo))
			return
		}
		resp.Diagnostics.AddError("Failed to read repository webhook", err.Error())
		return
	}

	data.ID = types.StringValue(fmt.Sprintf("%d", hook.ID))
	data.Username = types.StringValue(owner)
	data.Name = types.StringValue(repo)
	data.Type = types.StringValue(hook.Type)
	data.URL = types.StringValue(hookConfigValue(hook, "url"))
	data.ContentType = types.StringValue(hookConfigValue(hook, "content_type"))
	data.Secret = types.StringValue(hookConfigValue(hook, "secret"))
	data.AuthorizationHeader = types.StringValue(hook.AuthorizationHeader)
	data.Events = stringSliceToListValue(ctx, hook.Events)
	data.BranchFilter = types.StringValue(hook.BranchFilter)
	data.Active = types.BoolValue(hook.Active)
	data.CreatedAt = types.StringValue(timeToString(hook.Created))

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
		} else {
			resp.Diagnostics.Append(diags...)
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
