package provider

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	repoFilePath   = "file_path"
	encodingBase64 = "base64"
	encodingText   = "text"
)

// repoLocks serializes ref updates per repo/branch to avoid concurrent pushes.
var repoLocks sync.Map

func repoLockKey(owner, repo, branch string) string {
	return strings.ToLower(fmt.Sprintf("%s/%s/%s", owner, repo, branch))
}

func getRepoMutex(owner, repo, branch string) *sync.Mutex {
	key := repoLockKey(owner, repo, branch)
	m, _ := repoLocks.LoadOrStore(key, &sync.Mutex{})
	mutex, ok := m.(*sync.Mutex)
	if !ok {
		mutex = &sync.Mutex{}
	}

	return mutex
}

func buildRepositoryFileID(owner, repo, branch, filePath string) string {
	return fmt.Sprintf("%s/%s/%s/%s", owner, repo, url.QueryEscape(branch), url.QueryEscape(filePath))
}

func parseRepositoryFileID(id string) (string, string, string, string, error) {
	parts := strings.SplitN(id, "/", 4)
	if len(parts) != 4 {
		return "", "", "", "", fmt.Errorf("unexpected ID format (%q), expected <username>/<repo>/<branch>/<file_path>", id)
	}

	branch, err := url.QueryUnescape(parts[2])
	if err != nil {
		return "", "", "", "", fmt.Errorf("invalid branch in ID %q: %w", id, err)
	}

	filePath, err := url.QueryUnescape(parts[3])
	if err != nil {
		return "", "", "", "", fmt.Errorf("invalid file path in ID %q: %w", id, err)
	}

	return parts[0], parts[1], branch, filePath, nil
}

var (
	_ resource.Resource                = &GiteaRepositoryFileResource{}
	_ resource.ResourceWithImportState = &GiteaRepositoryFileResource{}
)

func NewGiteaRepositoryFileResource() resource.Resource {
	return &GiteaRepositoryFileResource{}
}

type GiteaRepositoryFileResource struct {
	client *gitea.Client
}

type GiteaRepositoryFileResourceModel struct {
	ID            types.String `tfsdk:"id"`
	Username      types.String `tfsdk:"username"`
	Name          types.String `tfsdk:"name"`
	FilePath      types.String `tfsdk:"file_path"`
	Encoding      types.String `tfsdk:"encoding"`
	Content       types.String `tfsdk:"content"`
	Branch        types.String `tfsdk:"branch"`
	Overwrite     types.Bool   `tfsdk:"overwrite"`
	CommitMessage types.String `tfsdk:"commit_message"`
	FileSHA       types.String `tfsdk:"file_sha"`
	LastCommitSHA types.String `tfsdk:"last_commit_sha"`
	Size          types.Int64  `tfsdk:"size"`
	CreatedAt     types.String `tfsdk:"created_at"`
}

func (r *GiteaRepositoryFileResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_file"
}

func (r *GiteaRepositoryFileResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_repository_file` manages a file in a Gitea repository.\n\n" +
			"If the file does not exist it will be created. If the file exists and `overwrite` is `false`, an error is returned.\n",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The repository file ID.",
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
			"file_path": schema.StringAttribute{
				Required:    true,
				Description: "The path to the file relative to the root of the repository.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"encoding": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("text"),
				Description: "The encoding of the file content. Currently only `base64` and `text` are supported. Defaults to `text`.",
				Validators: []validator.String{
					validateEncoding{},
				},
			},
			"content": schema.StringAttribute{
				Required:      true,
				Description:   "The content of the file.",
				PlanModifiers: []planmodifier.String{fileContentModifier{}},
			},
			"branch": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "The branch to create or modify the file in. If not provided, the default branch will be used.",
			},
			"overwrite": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether to overwrite the file if it already exists. This is only applicable when creating a new file.",
			},
			"commit_message": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString(""),
				Description:   "The commit message to use when creating or updating the file. If not supplied, a default message will be used.",
				PlanModifiers: []planmodifier.String{alwaysSuppressDiffModifier{}},
			},
			"file_sha": schema.StringAttribute{
				Computed:    true,
				Description: "The SHA of the file.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"last_commit_sha": schema.StringAttribute{
				Computed:    true,
				Description: "The SHA of the last commit.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"size": schema.Int64Attribute{
				Computed:    true,
				Description: "The size of the file in bytes.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The creation date of the file commit.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *GiteaRepositoryFileResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *GiteaRepositoryFileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GiteaRepositoryFileResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	username := strings.ToLower(data.Username.ValueString())
	name := strings.ToLower(data.Name.ValueString())
	filePath := strings.TrimPrefix(data.FilePath.ValueString(), "/")
	branch := data.Branch.ValueString()
	commitMessage := data.CommitMessage.ValueString()
	overwrite := data.Overwrite.ValueBool()

	fileContent, err := encodeFileContent(data)
	if err != nil {
		resp.Diagnostics.AddError("Failed to encode file content", err.Error())
		return
	}

	getRepoMutex(username, name, branch).Lock()
	defer getRepoMutex(username, name, branch).Unlock()

	content, respGet, err := r.client.GetContents(username, name, branch, filePath)
	exists := false
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			exists = false
		} else {
			resp.Diagnostics.AddError("Failed to check file existence", err.Error())
			return
		}
	} else if respGet != nil && respGet.StatusCode == http.StatusOK {
		exists = true
	}

	var fileResponse *gitea.FileResponse

	if exists {
		if !overwrite {
			resp.Diagnostics.AddError("Failed to create file", "file already exists and overwrite is not allowed")
			return
		}

		updateOpts := gitea.UpdateFileOptions{
			Content: fileContent,
			SHA:     content.SHA,
			FileOptions: gitea.FileOptions{
				Message:    commitMessage,
				BranchName: branch,
			},
		}

		for attempts, backoff := 0, 200*time.Millisecond; ; attempts, backoff = attempts+1, backoff*2 {
			var respU *gitea.Response
			fileResponse, respU, err = r.client.UpdateFile(username, name, filePath, updateOpts)
			if err == nil {
				break
			}
			if shouldRetryPush(respU, err) && attempts < 5 {
				if fresh, _, gerr := r.client.GetContents(username, name, branch, filePath); gerr == nil && fresh != nil {
					updateOpts.SHA = fresh.SHA
				}
				time.Sleep(backoff)
				continue
			}
			resp.Diagnostics.AddError("Failed to update file", err.Error())
			return
		}
	} else {
		createOpts := gitea.CreateFileOptions{
			Content: fileContent,
			FileOptions: gitea.FileOptions{
				Message:    commitMessage,
				BranchName: branch,
			},
		}

		for attempts, backoff := 0, 200*time.Millisecond; ; attempts, backoff = attempts+1, backoff*2 {
			var respC *gitea.Response
			fileResponse, respC, err = r.client.CreateFile(username, name, filePath, createOpts)
			if err == nil {
				break
			}
			if shouldRetryPush(respC, err) && attempts < 5 {
				time.Sleep(backoff)
				continue
			}
			resp.Diagnostics.AddError("Failed to create file", err.Error())
			return
		}
	}

	setRepositoryFileResourceData(ctx, fileResponse, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryFileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GiteaRepositoryFileResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	username, name, branch, filePath, err := parseRepositoryFileID(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse repository file ID", err.Error())
		return
	}

	data.Username = types.StringValue(username)
	data.Name = types.StringValue(name)
	data.Branch = types.StringValue(branch)
	data.FilePath = types.StringValue(filePath)

	content, respGet, err := r.client.GetContents(username, name, branch, filePath)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read repository file", err.Error())
		return
	}

	result := &gitea.FileResponse{
		Content: content,
	}

	if content.LastCommitSha != nil && *content.LastCommitSha != "" {
		commit, respC, err := r.client.GetSingleCommit(username, name, *content.LastCommitSha)
		if err != nil {
			resp.Diagnostics.AddError("Failed to read repository file commit", err.Error())
			return
		}
		if respC != nil && respC.StatusCode != http.StatusOK {
			resp.Diagnostics.AddError("Failed to read repository file commit", respC.Status)
			return
		}

		created := time.Time{}
		if commit.RepoCommit != nil {
			if commit.RepoCommit.Committer != nil {
				if t, ok := parseRFC3339Maybe(commit.RepoCommit.Committer.Date); ok {
					created = t
				}
			}
			if created.IsZero() && commit.RepoCommit.Author != nil {
				if t, ok := parseRFC3339Maybe(commit.RepoCommit.Author.Date); ok {
					created = t
				}
			}
		}
		if created.IsZero() {
			created = commit.Created
		}

		result.Commit = &gitea.FileCommitResponse{
			CommitMeta: gitea.CommitMeta{
				URL:     commit.URL,
				SHA:     commit.SHA,
				Created: created,
			},
			Author:    commit.RepoCommit.Author,
			Committer: commit.RepoCommit.Committer,
			HTMLURL:   commit.HTMLURL,
			Parents:   commit.Parents,
			Message:   commit.RepoCommit.Message,
			Tree:      commit.RepoCommit.Tree,
		}
	}

	setRepositoryFileResourceData(ctx, result, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryFileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GiteaRepositoryFileResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()
	username := data.Username.ValueString()
	filePath := data.FilePath.ValueString()
	branch := data.Branch.ValueString()
	commitMessage := data.CommitMessage.ValueString()
	fileSHA := data.FileSHA.ValueString()

	content, err := encodeFileContent(data)
	if err != nil {
		resp.Diagnostics.AddError("Failed to encode file content", err.Error())
		return
	}

	opts := gitea.UpdateFileOptions{
		FileOptions: gitea.FileOptions{
			Message:    commitMessage,
			BranchName: branch,
		},
		SHA:     fileSHA,
		Content: content,
	}

	getRepoMutex(username, name, branch).Lock()
	defer getRepoMutex(username, name, branch).Unlock()

	var fileResponse *gitea.FileResponse

	for attempts, backoff := 0, 200*time.Millisecond; ; attempts, backoff = attempts+1, backoff*2 {
		var respU *gitea.Response
		fileResponse, respU, err = r.client.UpdateFile(username, name, filePath, opts)
		if err == nil {
			break
		}
		if shouldRetryPush(respU, err) && attempts < 5 {
			if fresh, _, gerr := r.client.GetContents(username, name, branch, filePath); gerr == nil && fresh != nil {
				opts.SHA = fresh.SHA
			}
			time.Sleep(backoff)
			continue
		}
		resp.Diagnostics.AddError("Failed to update file", err.Error())
		return
	}

	setRepositoryFileResourceData(ctx, fileResponse, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaRepositoryFileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data GiteaRepositoryFileResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := data.Username.ValueString()
	name := data.Name.ValueString()
	filePath := data.FilePath.ValueString()
	fileSHA := data.FileSHA.ValueString()
	branch := data.Branch.ValueString()

	getRepoMutex(owner, name, branch).Lock()
	defer getRepoMutex(owner, name, branch).Unlock()

	var err error

	for attempts, backoff := 0, 200*time.Millisecond; ; attempts, backoff = attempts+1, backoff*2 {
		var respD *gitea.Response
		respD, err = r.client.DeleteFile(owner, name, filePath, gitea.DeleteFileOptions{
			SHA: fileSHA,
			FileOptions: gitea.FileOptions{
				BranchName: branch,
			},
		})
		if err == nil {
			break
		}
		if shouldRetryPush(respD, err) && attempts < 5 {
			time.Sleep(backoff)
			continue
		}
		resp.Diagnostics.AddError("Failed to delete file", err.Error())
		return
	}
}

func (r *GiteaRepositoryFileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func encodeFileContent(data GiteaRepositoryFileResourceModel) (string, error) {
	content := data.Content.ValueString()

	switch data.Encoding.ValueString() {
	case encodingText:
		return base64.StdEncoding.EncodeToString([]byte(content)), nil
	case encodingBase64:
		return content, nil
	default:
		return "", fmt.Errorf("encoding must be one of 'base64' or 'text'")
	}
}

func setRepositoryFileResourceData(ctx context.Context, response *gitea.FileResponse, data *GiteaRepositoryFileResourceModel) {
	data.FilePath = types.StringValue(response.Content.Path)
	data.ID = types.StringValue(buildRepositoryFileID(
		data.Username.ValueString(),
		data.Name.ValueString(),
		data.Branch.ValueString(),
		response.Content.Path,
	))
	data.FileSHA = types.StringValue(response.Content.SHA)

	lastCommitSHA := ""
	if response.Commit != nil {
		lastCommitSHA = response.Commit.SHA
	}
	data.LastCommitSHA = types.StringValue(lastCommitSHA)
	data.Size = types.Int64Value(response.Content.Size)

	data.Content = types.StringValue(derefString(response.Content.Content))

	created := resolveCommitCreated(response.Commit)
	if !created.IsZero() {
		data.CreatedAt = types.StringValue(timeToString(created))
	} else {
		data.CreatedAt = types.StringValue("")
	}
}

func resolveCommitCreated(c *gitea.FileCommitResponse) time.Time {
	if c == nil {
		return time.Time{}
	}
	if c.Committer != nil {
		if t, ok := parseRFC3339Maybe(c.Committer.Date); ok {
			return t
		}
	}
	if c.Author != nil {
		if t, ok := parseRFC3339Maybe(c.Author.Date); ok {
			return t
		}
	}

	return c.Created
}

func parseRFC3339Maybe(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}

	return time.Time{}, false
}

var pushRejectedRegex = regexp.MustCompile(`failed to push some refs`)

func shouldRetryPush(resp *gitea.Response, err error) bool {
	if resp != nil && resp.StatusCode == http.StatusConflict {
		return true
	}
	if err == nil {
		return false
	}

	msg := err.Error()
	if strings.Contains(msg, "PushRejected") || strings.Contains(msg, "cannot lock ref") {
		return true
	}

	return pushRejectedRegex.MatchString(msg)
}

type validateEncoding struct{}

func (v validateEncoding) Description(_ context.Context) string {
	return "encoding must be 'base64' or 'text'"
}

func (v validateEncoding) MarkdownDescription(_ context.Context) string {
	return "encoding must be `base64` or `text`"
}

func (v validateEncoding) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()
	if value != encodingBase64 && value != encodingText {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid encoding",
			fmt.Sprintf("Invalid encoding type: %s. Allowed values are 'base64' and 'text'", value),
		)
	}
}

type fileContentModifier struct{}

func (m fileContentModifier) Description(_ context.Context) string {
	return "Suppresses diffs when the decoded base64 state value matches the configured text content."
}

func (m fileContentModifier) MarkdownDescription(_ context.Context) string {
	return "Suppresses diffs when the decoded base64 state value matches the configured text content."
}

func (m fileContentModifier) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.PlanValue.IsUnknown() || req.PlanValue.IsNull() ||
		req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}

	old := req.StateValue.ValueString()
	planned := req.PlanValue.ValueString()

	var oldDecoded string
	if decoded, err := base64.StdEncoding.DecodeString(old); err != nil {
		oldDecoded = old
	} else {
		oldDecoded = string(decoded)
	}

	if oldDecoded == planned {
		resp.PlanValue = req.StateValue
	}
}

type alwaysSuppressDiffModifier struct{}

func (m alwaysSuppressDiffModifier) Description(_ context.Context) string {
	return "Suppresses diffs for write-only attributes."
}

func (m alwaysSuppressDiffModifier) MarkdownDescription(_ context.Context) string {
	return "Suppresses diffs for write-only attributes."
}

func (m alwaysSuppressDiffModifier) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}

	resp.PlanValue = req.StateValue
}
