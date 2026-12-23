package provider

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaRepositoryFileDataSource{}

func NewGiteaRepositoryFileDataSource() datasource.DataSource {
	return &GiteaRepositoryFileDataSource{}
}

type GiteaRepositoryFileDataSource struct {
	client *gitea.Client
}

type GiteaRepositoryFileDataSourceModel struct {
	ID            types.String `tfsdk:"id"`
	Username      types.String `tfsdk:"username"`
	Name          types.String `tfsdk:"name"`
	FilePath      types.String `tfsdk:"file_path"`
	Branch        types.String `tfsdk:"branch"`
	FileSHA       types.String `tfsdk:"file_sha"`
	LastCommitSHA types.String `tfsdk:"last_commit_sha"`
	Size          types.Int64  `tfsdk:"size"`
	Content       types.String `tfsdk:"content"`
	CommitMessage types.String `tfsdk:"commit_message"`
	CreatedAt     types.String `tfsdk:"created_at"`
}

func (d *GiteaRepositoryFileDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository_file"
}

func (d *GiteaRepositoryFileDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a single file from a repository.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The repository file resource ID.",
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"file_path": schema.StringAttribute{
				Required:    true,
				Description: "The path to the file relative to the repository root.",
			},
			"branch": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The branch to read from. Defaults to the default branch if empty.",
			},
			"file_sha": schema.StringAttribute{
				Computed:    true,
				Description: "The file blob SHA.",
			},
			"last_commit_sha": schema.StringAttribute{
				Computed:    true,
				Description: "The last commit SHA touching the file.",
			},
			"size": schema.Int64Attribute{
				Computed:    true,
				Description: "The file size in bytes.",
			},
			"content": schema.StringAttribute{
				Computed:    true,
				Description: "The base64-encoded file content.",
			},
			"commit_message": schema.StringAttribute{
				Computed:    true,
				Description: "The commit message of the last commit that modified this file.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The timestamp of the last commit that modified this file.",
			},
		},
	}
}

func (d *GiteaRepositoryFileDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*gitea.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *gitea.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = client
}

func (d *GiteaRepositoryFileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaRepositoryFileDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.Username.ValueString())
	repo := strings.ToLower(data.Name.ValueString())
	filePath := strings.TrimPrefix(data.FilePath.ValueString(), "/")
	branch := data.Branch.ValueString()

	content, respGet, err := d.client.GetContents(owner, repo, branch, filePath)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.Diagnostics.AddError("Failed to read repository file", fmt.Sprintf("file not found: %s", filePath))
			return
		}
		resp.Diagnostics.AddError("Failed to read repository file", err.Error())
		return
	}

	result := &gitea.FileResponse{
		Content: content,
	}

	if content.LastCommitSha != nil && *content.LastCommitSha != "" {
		commit, respC, err := d.client.GetSingleCommit(owner, repo, *content.LastCommitSha)
		if err != nil {
			resp.Diagnostics.AddError("Failed to read repository file", err.Error())
			return
		}
		if respC != nil && respC.StatusCode >= 400 {
			resp.Diagnostics.AddError("Failed to read repository file commit", respC.Status)
			return
		}

		result.Commit = &gitea.FileCommitResponse{
			CommitMeta: gitea.CommitMeta{
				URL:     commit.URL,
				SHA:     commit.SHA,
				Created: resolveCommitCreatedFromRepoCommit(commit),
			},
			Author:    commit.RepoCommit.Author,
			Committer: commit.RepoCommit.Committer,
			HTMLURL:   commit.HTMLURL,
			Parents:   commit.Parents,
			Message:   commit.RepoCommit.Message,
			Tree:      commit.RepoCommit.Tree,
		}
	}

	data.ID = types.StringValue(buildRepositoryFileID(owner, repo, branch, content.Path))

	data.FilePath = types.StringValue(content.Path)
	data.FileSHA = types.StringValue(content.SHA)

	lastCommitSHA := ""
	if result.Commit != nil {
		lastCommitSHA = result.Commit.SHA
		data.CommitMessage = types.StringValue(result.Commit.Message)
	}
	data.LastCommitSHA = types.StringValue(lastCommitSHA)
	data.Size = types.Int64Value(content.Size)
	data.Content = types.StringValue(derefString(content.Content))

	created := resolveCommitCreated(result.Commit)
	if !created.IsZero() {
		data.CreatedAt = types.StringValue(timeToString(created))
	} else {
		data.CreatedAt = types.StringValue("")
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func resolveCommitCreatedFromRepoCommit(c *gitea.Commit) time.Time {
	if c == nil || c.RepoCommit == nil {
		return time.Time{}
	}
	if c.RepoCommit.Committer != nil {
		if t, ok := parseRFC3339Maybe(c.RepoCommit.Committer.Date); ok {
			return t
		}
	}
	if c.RepoCommit.Author != nil {
		if t, ok := parseRFC3339Maybe(c.RepoCommit.Author.Date); ok {
			return t
		}
	}

	return c.Created
}
