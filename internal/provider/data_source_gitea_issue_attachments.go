package provider

import (
	"context"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &GiteaIssueAttachmentsDataSource{}

func NewGiteaIssueAttachmentsDataSource() datasource.DataSource {
	return &GiteaIssueAttachmentsDataSource{}
}

type GiteaIssueAttachmentsDataSource struct {
	client *gitea.Client
}

type GiteaIssueAttachmentsDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	IssueIndex      types.Int64  `tfsdk:"issue_index"`
	Attachments     types.List   `tfsdk:"attachments"`
}

func (d *GiteaIssueAttachmentsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_issue_attachments"
}

func (d *GiteaIssueAttachmentsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists attachments of a repository issue.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The issue attachments resource ID.",
			},
			repositoryOwnerField: schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
			},
			repositoryNameField: schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"issue_index": schema.Int64Attribute{
				Required:    true,
				Description: "The issue index.",
			},
			"attachments": schema.ListAttribute{
				Computed:    true,
				Description: "The issue attachments.",
				ElementType: attachmentModelType,
			},
		},
	}
}

func (d *GiteaIssueAttachmentsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaIssueAttachmentsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaIssueAttachmentsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	issueIndex := data.IssueIndex.ValueInt64()

	attachments, _, err := d.client.ListIssueAttachments(owner, repo, issueIndex)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read issue attachments", err.Error())
		return
	}

	attachmentsList, diags := attachmentsListValue(ctx, attachments)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildThreePartID(owner, repo, formatInt64(issueIndex)))
	data.Attachments = attachmentsList

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

var _ datasource.DataSource = &GiteaIssueCommentAttachmentsDataSource{}

func NewGiteaIssueCommentAttachmentsDataSource() datasource.DataSource {
	return &GiteaIssueCommentAttachmentsDataSource{}
}

type GiteaIssueCommentAttachmentsDataSource struct {
	client *gitea.Client
}

type GiteaIssueCommentAttachmentsDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	CommentID       types.Int64  `tfsdk:"comment_id"`
	Attachments     types.List   `tfsdk:"attachments"`
}

func (d *GiteaIssueCommentAttachmentsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_issue_comment_attachments"
}

func (d *GiteaIssueCommentAttachmentsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists attachments of a repository issue comment.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The issue comment attachments resource ID.",
			},
			repositoryOwnerField: schema.StringAttribute{
				Required:    true,
				Description: "The repository owner.",
			},
			repositoryNameField: schema.StringAttribute{
				Required:    true,
				Description: "The repository name.",
			},
			"comment_id": schema.Int64Attribute{
				Required:    true,
				Description: "The issue comment ID.",
			},
			"attachments": schema.ListAttribute{
				Computed:    true,
				Description: "The issue comment attachments.",
				ElementType: attachmentModelType,
			},
		},
	}
}

func (d *GiteaIssueCommentAttachmentsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *GiteaIssueCommentAttachmentsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GiteaIssueCommentAttachmentsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	commentID := data.CommentID.ValueInt64()

	attachments, _, err := d.client.ListIssueCommentAttachments(owner, repo, commentID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read issue comment attachments", err.Error())
		return
	}

	attachmentsList, diags := attachmentsListValue(ctx, attachments)
	resp.Diagnostics.Append(diags...)

	data.ID = types.StringValue(buildThreePartID(owner, repo, formatInt64(commentID)))
	data.Attachments = attachmentsList

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func formatInt64(v int64) string {
	return strconv.FormatInt(v, 10)
}
