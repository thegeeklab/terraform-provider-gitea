package provider

import (
	"context"
	"fmt"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &GiteaGitHookResource{}

func NewGiteaGitHookResource() resource.Resource {
	return &GiteaGitHookResource{}
}

type GiteaGitHookResource struct {
	client *gitea.Client
}

type GiteaGitHookResourceModel struct {
	ID      types.String `tfsdk:"id"`
	User    types.String `tfsdk:"user"`
	Repo    types.String `tfsdk:"repo"`
	Name    types.String `tfsdk:"name"`
	Content types.String `tfsdk:"content"`
}

func (r *GiteaGitHookResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_git_hook"
}

func (r *GiteaGitHookResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_git_hook` manages git hooks on a repository.\n" +
			"import is currently not supported\n\n" +
			"WARNING: using this resource requires to enable server side hooks " +
			"which are known to cause [security issues](https://github.com/go-gitea/gitea/pull/13058)!\n\n" +
			"if you want to proceed, you need to enable server side hooks as stated" +
			" [here](https://docs.gitea.com/administration/config-cheat-sheet/#security-security)",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the git hook to configure",
			},
			"repo": schema.StringAttribute{
				Required:    true,
				Description: "The repository that this hook belongs too.",
			},
			"user": schema.StringAttribute{
				Required:    true,
				Description: "The user (or organisation) owning the repo this hook belongs too",
			},
			"content": schema.StringAttribute{
				Required:    true,
				Description: "Content of the git hook",
			},
		},
	}
}

func (r *GiteaGitHookResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaGitHookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaGitHookResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.updateGitHook(&data); err != nil {
		resp.Diagnostics.AddError("Failed to create git hook", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaGitHookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaGitHookResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitHook, _, err := r.client.GetRepoGitHook(data.User.ValueString(), data.Repo.ValueString(), data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read git hook", err.Error())
		return
	}

	setGitHookResourceData(data.User.ValueString(), data.Repo.ValueString(), gitHook, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaGitHookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaGitHookResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.updateGitHook(&data); err != nil {
		resp.Diagnostics.AddError("Failed to update git hook", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaGitHookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaGitHookResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.DeleteRepoGitHook(data.User.ValueString(), data.Repo.ValueString(), data.Name.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to delete git hook", err.Error())
	}
}

func (r *GiteaGitHookResource) updateGitHook(data *GiteaGitHookResourceModel) error {
	user := data.User.ValueString()
	repo := data.Repo.ValueString()
	name := data.Name.ValueString()

	opts := gitea.EditGitHookOption{
		Content: data.Content.ValueString(),
	}

	if _, err := r.client.EditRepoGitHook(user, repo, name, opts); err != nil {
		return err
	}

	gitHook, _, err := r.client.GetRepoGitHook(user, repo, name)
	if err != nil {
		return err
	}

	setGitHookResourceData(user, repo, gitHook, data)

	return nil
}

func setGitHookResourceData(user, repo string, gitHook *gitea.GitHook, data *GiteaGitHookResourceModel) {
	data.ID = types.StringValue(fmt.Sprintf("%s/%s/%s", user, repo, gitHook.Name))
	data.User = types.StringValue(user)
	data.Repo = types.StringValue(repo)
	data.Name = types.StringValue(gitHook.Name)
	data.Content = types.StringValue(gitHook.Content)
}
