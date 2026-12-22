package provider

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &GiteaTeamMembershipResource{}
	_ resource.ResourceWithImportState = &GiteaTeamMembershipResource{}
)

func NewGiteaTeamMembershipResource() resource.Resource {
	return &GiteaTeamMembershipResource{}
}

type GiteaTeamMembershipResource struct {
	client *gitea.Client
}

type GiteaTeamMembershipResourceModel struct {
	ID       types.String `tfsdk:"id"`
	TeamID   types.Int64  `tfsdk:"team_id"`
	Username types.String `tfsdk:"username"`
}

func (r *GiteaTeamMembershipResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_membership"
}

func (r *GiteaTeamMembershipResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_team_membership` manages a single user's membership of a single team.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"team_id": schema.Int64Attribute{
				Required:    true,
				Description: "The ID of the team.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The username of the team member.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *GiteaTeamMembershipResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaTeamMembershipResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaTeamMembershipResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.AddTeamMember(data.TeamID.ValueInt64(), data.Username.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to create team membership", err.Error())
		return
	}

	setTeamMembershipData(data.TeamID.ValueInt64(), data.Username.ValueString(), &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTeamMembershipResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaTeamMembershipResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	teamID, username, err := parseTeamMembershipID(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse team membership ID", err.Error())
		return
	}

	_, respGet, err := r.client.GetTeamMember(int64(teamID), username)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read team membership", err.Error())
		return
	}

	setTeamMembershipData(int64(teamID), username, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTeamMembershipResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaTeamMembershipResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTeamMembershipResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaTeamMembershipResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	teamID, username, err := parseTeamMembershipID(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse team membership ID", err.Error())
		return
	}

	respDelete, err := r.client.RemoveTeamMember(int64(teamID), username)
	if err != nil && (respDelete == nil || respDelete.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Failed to delete team membership", err.Error())
	}
}

func (r *GiteaTeamMembershipResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	teamID, username, err := parseTeamMembershipID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to import team membership", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("team_id"), teamID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("username"), username)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), fmt.Sprintf("%d/%s", teamID, username))...)
}

func parseTeamMembershipID(id string) (int, string, error) {
	parts := strings.SplitN(id, "/", 2)
	if len(parts) != 2 {
		if idx := strings.LastIndex(id, "_"); idx > 0 {
			parts = []string{id[:idx], id[idx+1:]}
		}
	}
	if len(parts) != 2 {
		return 0, "", fmt.Errorf("unexpected ID format (%q), expected <team_id>/<username>", id)
	}

	teamID64, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, "", fmt.Errorf("invalid team_id in ID %q: %w", id, err)
	}

	return int(teamID64), parts[1], nil
}

func setTeamMembershipData(teamID int64, username string, data *GiteaTeamMembershipResourceModel) {
	data.ID = types.StringValue(fmt.Sprintf("%d/%s", teamID, username))
	data.TeamID = types.Int64Value(teamID)
	data.Username = types.StringValue(username)
}
