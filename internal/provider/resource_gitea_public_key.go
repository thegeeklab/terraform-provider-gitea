package provider

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &GiteaPublicKeyResource{}
	_ resource.ResourceWithImportState = &GiteaPublicKeyResource{}
)

func NewGiteaPublicKeyResource() resource.Resource {
	return &GiteaPublicKeyResource{}
}

type GiteaPublicKeyResource struct {
	client *gitea.Client
}

type GiteaPublicKeyResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Title       types.String `tfsdk:"title"`
	Key         types.String `tfsdk:"key"`
	ReadOnly    types.Bool   `tfsdk:"read_only"`
	Username    types.String `tfsdk:"username"`
	Fingerprint types.String `tfsdk:"fingerprint"`
	Created     types.String `tfsdk:"created"`
	Type        types.String `tfsdk:"type"`
}

func (r *GiteaPublicKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_public_key"
}

func (r *GiteaPublicKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_public_key` manages SSH keys that are associated with users.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The public key ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"title": schema.StringAttribute{
				Required:    true,
				Description: "The title of the key to add.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"key": schema.StringAttribute{
				Required:      true,
				Sensitive:     true,
				Description:   "The armored SSH public key to add.",
				PlanModifiers: sshKeyPlanModifiers(),
			},
			"read_only": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether the key has only read access.",
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The user to associate the added key with.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"fingerprint": schema.StringAttribute{
				Computed:    true,
				Description: "The fingerprint of the key.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created": schema.StringAttribute{
				Computed:    true,
				Description: "The creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the key.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *GiteaPublicKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaPublicKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaPublicKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := gitea.CreateKeyOption{
		Title:    data.Title.ValueString(),
		Key:      data.Key.ValueString(),
		ReadOnly: data.ReadOnly.ValueBool(),
	}

	pubKey, _, err := r.client.AdminCreateUserPublicKey(data.Username.ValueString(), opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create public key", err.Error())
		return
	}

	setPublicKeyResourceData(pubKey, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaPublicKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaPublicKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse public key ID", err.Error())
		return
	}

	pubKey, respGet, err := r.client.GetPublicKey(id)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read public key", err.Error())
		return
	}

	setPublicKeyResourceData(pubKey, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaPublicKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaPublicKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// update = recreate
	if err := r.deletePublicKey(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to delete public key", err.Error())
		return
	}

	opts := gitea.CreateKeyOption{
		Title:    data.Title.ValueString(),
		Key:      data.Key.ValueString(),
		ReadOnly: data.ReadOnly.ValueBool(),
	}

	pubKey, _, err := r.client.AdminCreateUserPublicKey(data.Username.ValueString(), opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create public key", err.Error())
		return
	}

	setPublicKeyResourceData(pubKey, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaPublicKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaPublicKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.deletePublicKey(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to delete public key", err.Error())
	}
}

func (r *GiteaPublicKeyResource) deletePublicKey(_ context.Context, data *GiteaPublicKeyResourceModel) error {
	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		return err
	}

	resp, err := r.client.AdminDeleteUserPublicKey(data.Username.ValueString(), int(id))
	if err != nil && (resp == nil || resp.StatusCode != http.StatusNotFound) {
		return err
	}

	return nil
}

func (r *GiteaPublicKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func setPublicKeyResourceData(pubKey *gitea.PublicKey, data *GiteaPublicKeyResourceModel) {
	data.ID = types.StringValue(fmt.Sprintf("%d", pubKey.ID))
	data.Username = types.StringValue(pubKey.Owner.UserName)
	data.Key = types.StringValue(pubKey.Key)
	data.Title = types.StringValue(pubKey.Title)
	data.ReadOnly = types.BoolValue(pubKey.ReadOnly)
	data.Created = types.StringValue(timeToString(pubKey.Created))
	data.Fingerprint = types.StringValue(pubKey.Fingerprint)
	data.Type = types.StringValue(pubKey.KeyType)
}
