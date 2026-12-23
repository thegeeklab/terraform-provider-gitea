package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	orgName                   string = "name"
	orgFullName               string = "full_name"
	orgDescription            string = "description"
	orgWebsite                string = "website"
	orgLocation               string = "location"
	orgVisibility             string = "visibility"
	RepoAdminChangeTeamAccess string = "repo_admin_change_team_access"
)

var errOrganizationNotFound = errors.New("organization not found")

var (
	_ resource.Resource                 = &GiteaOrgResource{}
	_ resource.ResourceWithConfigure    = &GiteaOrgResource{}
	_ resource.ResourceWithImportState  = &GiteaOrgResource{}
	_ resource.ResourceWithUpgradeState = &GiteaOrgResource{}
)

func NewGiteaOrgResource() resource.Resource {
	return &GiteaOrgResource{}
}

type GiteaOrgResource struct {
	client *gitea.Client
}

type GiteaOrgResourceModel struct {
	ID                        types.String `tfsdk:"id"`
	Name                      types.String `tfsdk:"name"`
	FullName                  types.String `tfsdk:"full_name"`
	Description               types.String `tfsdk:"description"`
	Website                   types.String `tfsdk:"website"`
	Location                  types.String `tfsdk:"location"`
	RepoAdminChangeTeamAccess types.Bool   `tfsdk:"repo_admin_change_team_access"`
	AvatarURL                 types.String `tfsdk:"avatar_url"`
	Visibility                types.String `tfsdk:"visibility"`
	Repos                     types.List   `tfsdk:"repos"`
}

func (r *GiteaOrgResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_org"
}

func (r *GiteaOrgResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = orgResourceSchema()
}

func orgResourceSchema() schema.Schema {
	return schema.Schema{
		Version: 1,
		Description: "`gitea_org` manages a Gitea organization.\n\n" +
			"Organizations are a way to group repositories and abstract permission management in a Gitea instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The organization ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the organization without spaces.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"full_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The display name of the organization. Defaults to the value of `name`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "A description of this organization.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"website": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "A link to a website with more information about this organization.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"location": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The location of the organization.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repo_admin_change_team_access": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether repository admins can change team access permissions.",
			},
			"avatar_url": schema.StringAttribute{
				Computed:    true,
				Description: "The avatar URL.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"visibility": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("public"),
				Description: "The visibility of the organization. Can be `public`, `limited` or `private`.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(gitea.VisibleTypePublic),
						string(gitea.VisibleTypeLimited),
						string(gitea.VisibleTypePrivate),
					),
				},
			},
			"repos": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "The list of all repositories that are part of this organization.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *GiteaOrgResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	priorSchema := orgResourceSchema()

	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &priorSchema,
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var data GiteaOrgResourceModel

				resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
				if resp.Diagnostics.HasError() {
					return
				}

				if data.FullName.IsNull() {
					data.FullName = types.StringValue("")
				}
				if data.Description.IsNull() {
					data.Description = types.StringValue("")
				}
				if data.Website.IsNull() {
					data.Website = types.StringValue("")
				}
				if data.Location.IsNull() {
					data.Location = types.StringValue("")
				}
				if data.RepoAdminChangeTeamAccess.IsNull() {
					data.RepoAdminChangeTeamAccess = types.BoolValue(true)
				}
				if data.Visibility.IsNull() {
					data.Visibility = types.StringValue("public")
				}

				resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
			},
		},
	}
}

func (r *GiteaOrgResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaOrgResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaOrgResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := gitea.CreateOrgOption{
		Name:                      data.Name.ValueString(),
		FullName:                  data.FullName.ValueString(),
		Description:               data.Description.ValueString(),
		Website:                   data.Website.ValueString(),
		Location:                  data.Location.ValueString(),
		Visibility:                gitea.VisibleType(data.Visibility.ValueString()),
		RepoAdminChangeTeamAccess: data.RepoAdminChangeTeamAccess.ValueBool(),
	}

	org, _, err := r.client.CreateOrg(opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create organization", err.Error())
		return
	}

	repos, _ := getAllOrgRepos(r.client, org.Name)

	resp.Diagnostics.Append(setOrgResourceData(ctx, org, repos, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOrgResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaOrgResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse organization ID", err.Error())
		return
	}

	org, err := searchOrgByClientID(r.client, id)
	if err != nil {
		if errors.Is(err, errOrganizationNotFound) || strings.Contains(err.Error(), "could not be found") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read organization", err.Error())
		return
	}

	repos, err := getAllOrgRepos(r.client, org.Name)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read organization repositories", err.Error())
		return
	}

	resp.Diagnostics.Append(setOrgResourceData(ctx, org, repos, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOrgResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaOrgResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, respGet, err := r.client.GetOrg(data.Name.ValueString())
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			r.createFromModel(ctx, data, resp)
			return
		}
		resp.Diagnostics.AddError("Failed to read organization", err.Error())
		return
	}

	opts := gitea.EditOrgOption{
		FullName:                  data.FullName.ValueString(),
		Description:               data.Description.ValueString(),
		Website:                   data.Website.ValueString(),
		Location:                  data.Location.ValueString(),
		Visibility:                gitea.VisibleType(data.Visibility.ValueString()),
		RepoAdminChangeTeamAccess: boolPtr(data.RepoAdminChangeTeamAccess.ValueBool()),
	}

	respEdit, err := r.client.EditOrg(data.Name.ValueString(), opts)
	if err != nil {
		if respEdit != nil && respEdit.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to update organization", err.Error())
		return
	}

	org, respGet, err := r.client.GetOrg(data.Name.ValueString())
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read organization", err.Error())
		return
	}

	repos, err := getAllOrgRepos(r.client, org.Name)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read organization repositories", err.Error())
		return
	}

	resp.Diagnostics.Append(setOrgResourceData(ctx, org, repos, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOrgResource) createFromModel(ctx context.Context, data GiteaOrgResourceModel, resp *resource.UpdateResponse) {
	opts := gitea.CreateOrgOption{
		Name:                      data.Name.ValueString(),
		FullName:                  data.FullName.ValueString(),
		Description:               data.Description.ValueString(),
		Website:                   data.Website.ValueString(),
		Location:                  data.Location.ValueString(),
		Visibility:                gitea.VisibleType(data.Visibility.ValueString()),
		RepoAdminChangeTeamAccess: data.RepoAdminChangeTeamAccess.ValueBool(),
	}

	org, _, err := r.client.CreateOrg(opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create organization", err.Error())
		return
	}

	repos, _ := getAllOrgRepos(r.client, org.Name)

	resp.Diagnostics.Append(setOrgResourceData(ctx, org, repos, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaOrgResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaOrgResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respDelete, err := r.client.DeleteOrg(data.Name.ValueString())
	if err != nil && (respDelete == nil || respDelete.StatusCode != http.StatusNotFound) {
		resp.Diagnostics.AddError("Failed to delete organization", err.Error())
	}
}

func (r *GiteaOrgResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func searchOrgByClientID(c *gitea.Client, id int64) (*gitea.Organization, error) {
	for page := 1; page <= maxPaginatedPages; page++ {
		orgs, _, err := c.AdminListOrgs(gitea.AdminListOrgsOptions{
			ListOptions: gitea.ListOptions{
				Page:     page,
				PageSize: 50,
			},
		})
		if err != nil {
			return nil, err
		}

		if len(orgs) == 0 {
			return nil, errOrganizationNotFound
		}

		for _, org := range orgs {
			if org.ID == id {
				return org, nil
			}
		}
	}

	return nil, errOrganizationNotFound
}

func getAllOrgRepos(c *gitea.Client, orgName string) ([]string, error) {
	repos, err := collectPaginated(func(page int) ([]*gitea.Repository, error) {
		items, _, callErr := c.ListOrgRepos(orgName, gitea.ListOrgReposOptions{
			ListOptions: gitea.ListOptions{
				Page:     page,
				PageSize: 50,
			},
		})
		return items, callErr
	})
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(repos))
	for _, repo := range repos {
		names = append(names, repo.Name)
	}

	return names, nil
}

func setOrgResourceData(ctx context.Context, org *gitea.Organization, repos []string, data *GiteaOrgResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	data.ID = types.StringValue(fmt.Sprintf("%d", org.ID))
	data.Name = types.StringValue(org.Name)
	data.FullName = types.StringValue(org.FullName)
	data.AvatarURL = types.StringValue(org.AvatarURL)
	data.Description = types.StringValue(org.Description)
	data.Website = types.StringValue(org.Website)
	data.Location = types.StringValue(org.Location)
	data.RepoAdminChangeTeamAccess = types.BoolValue(org.RepoAdminChangeTeamAccess)
	data.Visibility = types.StringValue(org.Visibility)

	reposList, d := types.ListValueFrom(ctx, types.StringType, repos)
	diags.Append(d...)
	data.Repos = reposList

	return diags
}
