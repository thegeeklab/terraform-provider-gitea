package provider

import (
	"context"
	"fmt"
	"strconv"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &GiteaTeamMembersResource{}
	_ resource.ResourceWithImportState = &GiteaTeamMembersResource{}
)

func NewGiteaTeamMembersResource() resource.Resource {
	return &GiteaTeamMembersResource{}
}

type GiteaTeamMembersResource struct {
	client *gitea.Client
}

type GiteaTeamMembersResourceModel struct {
	ID      types.String `tfsdk:"id"`
	TeamID  types.Int64  `tfsdk:"team_id"`
	Members types.Set    `tfsdk:"members"`
}

func (r *GiteaTeamMembersResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_members"
}

func (r *GiteaTeamMembersResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_team_members` manages all members of a single team. This resource will be recreated on member changes.",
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
			"members": schema.SetAttribute{
				ElementType: types.StringType,
				Required:    true,
				Description: "The user names of the members of the team.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *GiteaTeamMembersResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaTeamMembersResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaTeamMembersResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	teamID := data.TeamID.ValueInt64()
	desired := setToStringSlice(ctx, data.Members)

	current, err := getTeamMembers(teamID, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team members", err.Error())
		return
	}

	toAdd, toRemove := teamMembersDiff(current, desired)

	for _, username := range toRemove {
		if _, err := r.client.RemoveTeamMember(teamID, username); err != nil {
			resp.Diagnostics.AddError("Failed to remove team member", err.Error())
			return
		}
	}

	for _, username := range toAdd {
		if _, err := r.client.AddTeamMember(teamID, username); err != nil {
			resp.Diagnostics.AddError("Failed to add team member", err.Error())
			return
		}
	}

	memberNames, err := getTeamMembers(teamID, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team members", err.Error())
		return
	}

	setTeamMembersData(ctx, teamID, memberNames, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTeamMembersResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaTeamMembersResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	teamID, err := parseTeamMembersID(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse team members ID", err.Error())
		return
	}

	memberNames, err := getTeamMembers(int64(teamID), r.client)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team members", err.Error())
		return
	}

	setTeamMembersData(ctx, int64(teamID), memberNames, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTeamMembersResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaTeamMembersResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaTeamMembersResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaTeamMembersResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	teamID, err := parseTeamMembersID(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse team members ID", err.Error())
		return
	}

	memberNames, err := getTeamMembers(int64(teamID), r.client)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read team members", err.Error())
		return
	}

	for _, username := range memberNames {
		if _, err := r.client.RemoveTeamMember(int64(teamID), username); err != nil {
			resp.Diagnostics.AddError("Failed to remove team member", err.Error())
			return
		}
	}
}

func (r *GiteaTeamMembersResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	teamID, err := parseTeamMembersID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to import team members", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("team_id"), teamID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), fmt.Sprintf("%d", teamID))...)
}

func parseTeamMembersID(id string) (int, error) {
	teamID, err := strconv.Atoi(id)
	if err != nil {
		return 0, fmt.Errorf("unexpected ID format (%q), expected <team_id>", id)
	}

	return teamID, nil
}

func getTeamMembers(teamID int64, client *gitea.Client) ([]string, error) {
	members, err := collectPaginated(func(page int) ([]*gitea.User, error) {
		items, _, callErr := client.ListTeamMembers(teamID, gitea.ListTeamMembersOptions{
			ListOptions: gitea.ListOptions{Page: page, PageSize: 50},
		})
		return items, callErr
	})
	if err != nil {
		return nil, err
	}

	memberNames := make([]string, 0, len(members))
	for _, m := range members {
		memberNames = append(memberNames, m.UserName)
	}

	return memberNames, nil
}

func teamMembersDiff(current, desired []string) ([]string, []string) {
	currentSet := make(map[string]struct{}, len(current))
	desiredSet := make(map[string]struct{}, len(desired))

	for _, name := range current {
		currentSet[name] = struct{}{}
	}
	for _, name := range desired {
		desiredSet[name] = struct{}{}
	}

	var toAdd, toRemove []string

	for _, name := range desired {
		if _, exists := currentSet[name]; !exists {
			toAdd = append(toAdd, name)
		}
	}

	for _, name := range current {
		if _, exists := desiredSet[name]; !exists {
			toRemove = append(toRemove, name)
		}
	}

	return toAdd, toRemove
}

func setTeamMembersData(ctx context.Context, teamID int64, memberNames []string, data *GiteaTeamMembersResourceModel) {
	data.ID = types.StringValue(fmt.Sprintf("%d", teamID))
	data.TeamID = types.Int64Value(teamID)
	data.Members = stringSliceToSetValue(ctx, memberNames)
}
