package provider

import (
	"bytes"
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

func repositoryIdentityAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		repositoryOwnerField: schema.StringAttribute{
			Required:      true,
			Description:   "The repository owner.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
		repositoryNameField: schema.StringAttribute{
			Required:      true,
			Description:   "The repository name.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
	}
}

func attachmentSchema(subjectField, subjectDescription string) map[string]schema.Attribute {
	attrs := repositoryIdentityAttributes()
	attrs[subjectField] = schema.Int64Attribute{
		Required:      true,
		Description:   subjectDescription,
		PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
	}
	attrs["id"] = schema.StringAttribute{
		Computed:    true,
		Description: "The attachment resource ID.",
	}
	attrs[sourcePathField] = schema.StringAttribute{
		Required:      true,
		Description:   "The local source file to upload.",
		PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
	attrs["name"] = schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "The attachment name. Defaults to the source file basename.",
	}
	attrs["attachment_id"] = schema.Int64Attribute{
		Computed:    true,
		Description: "The attachment ID.",
	}
	attrs["size"] = schema.Int64Attribute{
		Computed:    true,
		Description: "The attachment size in bytes.",
	}
	attrs["download_count"] = schema.Int64Attribute{
		Computed:    true,
		Description: "The attachment download count.",
	}
	attrs["uuid"] = schema.StringAttribute{
		Computed:    true,
		Description: "The attachment UUID.",
	}
	attrs["download_url"] = schema.StringAttribute{
		Computed:    true,
		Description: "The attachment download URL.",
	}
	attrs[createdAtField] = schema.StringAttribute{
		Computed:    true,
		Description: "The attachment creation timestamp.",
	}

	return attrs
}

type issueAttachmentModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	IssueIndex      types.Int64  `tfsdk:"issue_index"`
	SourcePath      types.String `tfsdk:"source_path"`
	Name            types.String `tfsdk:"name"`
	AttachmentID    types.Int64  `tfsdk:"attachment_id"`
	Size            types.Int64  `tfsdk:"size"`
	DownloadCount   types.Int64  `tfsdk:"download_count"`
	UUID            types.String `tfsdk:"uuid"`
	DownloadURL     types.String `tfsdk:"download_url"`
	CreatedAt       types.String `tfsdk:"created_at"`
}

type commentAttachmentModel struct {
	ID              types.String `tfsdk:"id"`
	RepositoryOwner types.String `tfsdk:"repository_owner"`
	Repository      types.String `tfsdk:"repository"`
	CommentID       types.Int64  `tfsdk:"comment_id"`
	SourcePath      types.String `tfsdk:"source_path"`
	Name            types.String `tfsdk:"name"`
	AttachmentID    types.Int64  `tfsdk:"attachment_id"`
	Size            types.Int64  `tfsdk:"size"`
	DownloadCount   types.Int64  `tfsdk:"download_count"`
	UUID            types.String `tfsdk:"uuid"`
	DownloadURL     types.String `tfsdk:"download_url"`
	CreatedAt       types.String `tfsdk:"created_at"`
}

func parseInt64IDPart(value, field string) (int64, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", field, value, err)
	}

	return parsed, nil
}

func setIssueAttachmentData(owner, repo string, attachment *gitea.Attachment, subjectID int64, data *issueAttachmentModel) {
	data.ID = types.StringValue(buildFourPartID(owner, repo, strconv.FormatInt(subjectID, 10), strconv.FormatInt(attachment.ID, 10)))
	data.RepositoryOwner = types.StringValue(owner)
	data.Repository = types.StringValue(repo)
	data.IssueIndex = types.Int64Value(subjectID)
	data.AttachmentID = types.Int64Value(attachment.ID)
	data.Name = types.StringValue(attachment.Name)
	data.Size = types.Int64Value(attachment.Size)
	data.DownloadCount = types.Int64Value(attachment.DownloadCount)
	data.UUID = types.StringValue(attachment.UUID)
	data.DownloadURL = types.StringValue(attachment.DownloadURL)
	data.CreatedAt = types.StringValue(timeToString(attachment.Created))
}

func setCommentAttachmentData(owner, repo string, attachment *gitea.Attachment, subjectID int64, data *commentAttachmentModel) {
	data.ID = types.StringValue(buildFourPartID(owner, repo, strconv.FormatInt(subjectID, 10), strconv.FormatInt(attachment.ID, 10)))
	data.RepositoryOwner = types.StringValue(owner)
	data.Repository = types.StringValue(repo)
	data.CommentID = types.Int64Value(subjectID)
	data.AttachmentID = types.Int64Value(attachment.ID)
	data.Name = types.StringValue(attachment.Name)
	data.Size = types.Int64Value(attachment.Size)
	data.DownloadCount = types.Int64Value(attachment.DownloadCount)
	data.UUID = types.StringValue(attachment.UUID)
	data.DownloadURL = types.StringValue(attachment.DownloadURL)
	data.CreatedAt = types.StringValue(timeToString(attachment.Created))
}

var (
	_ resource.Resource                = &GiteaIssueAttachmentResource{}
	_ resource.ResourceWithImportState = &GiteaIssueAttachmentResource{}
)

func NewGiteaIssueAttachmentResource() resource.Resource {
	return &GiteaIssueAttachmentResource{}
}

type GiteaIssueAttachmentResource struct {
	client *gitea.Client
}

func (r *GiteaIssueAttachmentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_issue_attachment"
}

func (r *GiteaIssueAttachmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_issue_attachment` manages an issue attachment.\n\n" +
			"Import expects the resource ID in the form `owner:repo:issue_index:attachment_id`.",
		Attributes: attachmentSchema("issue_index", "The issue index."),
	}
}

func (r *GiteaIssueAttachmentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureScopedResource(req, resp)
}

func (r *GiteaIssueAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data issueAttachmentModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	issueIndex := data.IssueIndex.ValueInt64()

	content, err := readLocalFile(data.SourcePath.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read source file", err.Error())
		return
	}

	name := basenameOrValue(data.SourcePath.ValueString(), data.Name.ValueString())

	attachment, _, err := r.client.CreateIssueAttachment(owner, repo, issueIndex, bytes.NewReader(content), name)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create issue attachment", err.Error())
		return
	}

	setIssueAttachmentData(owner, repo, attachment, issueIndex, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaIssueAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data issueAttachmentModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, repo, subjectPart, attachmentIDPart, err := parseFourPartID(data.ID.ValueString(), repositoryOwnerField, repositoryNameField, "issue_index", "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue attachment ID", err.Error())
		return
	}

	issueIndex, err := parseInt64IDPart(subjectPart, "issue_index")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue attachment ID", err.Error())
		return
	}

	attachmentID, err := parseInt64IDPart(attachmentIDPart, "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue attachment ID", err.Error())
		return
	}

	attachment, respGet, err := r.client.GetIssueAttachment(owner, repo, issueIndex, attachmentID)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read issue attachment", err.Error())
		return
	}

	setIssueAttachmentData(owner, repo, attachment, issueIndex, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaIssueAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data issueAttachmentModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, repo, subjectPart, attachmentIDPart, err := parseFourPartID(data.ID.ValueString(), repositoryOwnerField, repositoryNameField, "issue_index", "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue attachment ID", err.Error())
		return
	}

	issueIndex, err := parseInt64IDPart(subjectPart, "issue_index")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue attachment ID", err.Error())
		return
	}

	attachmentID, err := parseInt64IDPart(attachmentIDPart, "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue attachment ID", err.Error())
		return
	}

	if _, _, err := r.client.EditIssueAttachment(owner, repo, issueIndex, attachmentID, gitea.EditAttachmentOptions{Name: data.Name.ValueString()}); err != nil {
		resp.Diagnostics.AddError("Failed to update issue attachment", err.Error())
		return
	}

	attachment, _, err := r.client.GetIssueAttachment(owner, repo, issueIndex, attachmentID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read issue attachment", err.Error())
		return
	}

	setIssueAttachmentData(owner, repo, attachment, issueIndex, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaIssueAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data issueAttachmentModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, repo, subjectPart, attachmentIDPart, err := parseFourPartID(data.ID.ValueString(), repositoryOwnerField, repositoryNameField, "issue_index", "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue attachment ID", err.Error())
		return
	}

	issueIndex, err := parseInt64IDPart(subjectPart, "issue_index")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue attachment ID", err.Error())
		return
	}

	attachmentID, err := parseInt64IDPart(attachmentIDPart, "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue attachment ID", err.Error())
		return
	}

	if _, err := r.client.DeleteIssueAttachment(owner, repo, issueIndex, attachmentID); err != nil {
		resp.Diagnostics.AddError("Failed to delete issue attachment", err.Error())
	}
}

func (r *GiteaIssueAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	owner, repo, subject, attachmentID, err := parseFourPartID(req.ID, repositoryOwnerField, repositoryNameField, "issue_index", "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to import issue attachment", err.Error())
		return
	}

	issueIndex, err := strconv.ParseInt(subject, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to import issue attachment", err.Error())
		return
	}
	if _, err := strconv.ParseInt(attachmentID, 10, 64); err != nil {
		resp.Diagnostics.AddError("Failed to import issue attachment", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(repositoryOwnerField), owner)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(repositoryNameField), repo)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("issue_index"), issueIndex)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), buildFourPartID(owner, repo, subject, attachmentID))...)
}

var (
	_ resource.Resource                = &GiteaIssueCommentAttachmentResource{}
	_ resource.ResourceWithImportState = &GiteaIssueCommentAttachmentResource{}
)

func NewGiteaIssueCommentAttachmentResource() resource.Resource {
	return &GiteaIssueCommentAttachmentResource{}
}

type GiteaIssueCommentAttachmentResource struct {
	client *gitea.Client
}

func (r *GiteaIssueCommentAttachmentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_issue_comment_attachment"
}

func (r *GiteaIssueCommentAttachmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "`gitea_issue_comment_attachment` manages an issue comment attachment.\n\n" +
			"Import expects the resource ID in the form `owner:repo:comment_id:attachment_id`.",
		Attributes: attachmentSchema("comment_id", "The issue comment ID."),
	}
}

func (r *GiteaIssueCommentAttachmentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureScopedResource(req, resp)
}

func (r *GiteaIssueCommentAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data commentAttachmentModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner := strings.ToLower(data.RepositoryOwner.ValueString())
	repo := strings.ToLower(data.Repository.ValueString())
	commentID := data.CommentID.ValueInt64()

	content, err := readLocalFile(data.SourcePath.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read source file", err.Error())
		return
	}

	name := basenameOrValue(data.SourcePath.ValueString(), data.Name.ValueString())

	attachment, _, err := r.client.CreateIssueCommentAttachment(owner, repo, commentID, bytes.NewReader(content), name)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create issue comment attachment", err.Error())
		return
	}

	setCommentAttachmentData(owner, repo, attachment, commentID, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaIssueCommentAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data commentAttachmentModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, repo, subjectPart, attachmentIDPart, err := parseFourPartID(data.ID.ValueString(), repositoryOwnerField, repositoryNameField, "comment_id", "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue comment attachment ID", err.Error())
		return
	}

	commentID, err := parseInt64IDPart(subjectPart, "comment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue comment attachment ID", err.Error())
		return
	}

	attachmentID, err := parseInt64IDPart(attachmentIDPart, "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue comment attachment ID", err.Error())
		return
	}

	attachment, respGet, err := r.client.GetIssueCommentAttachment(owner, repo, commentID, attachmentID)
	if err != nil {
		if respGet != nil && respGet.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read issue comment attachment", err.Error())
		return
	}

	setCommentAttachmentData(owner, repo, attachment, commentID, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaIssueCommentAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data commentAttachmentModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, repo, subjectPart, attachmentIDPart, err := parseFourPartID(data.ID.ValueString(), repositoryOwnerField, repositoryNameField, "comment_id", "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue comment attachment ID", err.Error())
		return
	}

	commentID, err := parseInt64IDPart(subjectPart, "comment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue comment attachment ID", err.Error())
		return
	}

	attachmentID, err := parseInt64IDPart(attachmentIDPart, "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue comment attachment ID", err.Error())
		return
	}

	if _, _, err := r.client.EditIssueCommentAttachment(owner, repo, commentID, attachmentID, gitea.EditAttachmentOptions{Name: data.Name.ValueString()}); err != nil {
		resp.Diagnostics.AddError("Failed to update issue comment attachment", err.Error())
		return
	}

	attachment, _, err := r.client.GetIssueCommentAttachment(owner, repo, commentID, attachmentID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read issue comment attachment", err.Error())
		return
	}

	setCommentAttachmentData(owner, repo, attachment, commentID, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *GiteaIssueCommentAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data commentAttachmentModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, repo, subjectPart, attachmentIDPart, err := parseFourPartID(data.ID.ValueString(), repositoryOwnerField, repositoryNameField, "comment_id", "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue comment attachment ID", err.Error())
		return
	}

	commentID, err := parseInt64IDPart(subjectPart, "comment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue comment attachment ID", err.Error())
		return
	}

	attachmentID, err := parseInt64IDPart(attachmentIDPart, "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to parse issue comment attachment ID", err.Error())
		return
	}

	if _, err := r.client.DeleteIssueCommentAttachment(owner, repo, commentID, attachmentID); err != nil {
		resp.Diagnostics.AddError("Failed to delete issue comment attachment", err.Error())
	}
}

func (r *GiteaIssueCommentAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	owner, repo, subject, attachmentID, err := parseFourPartID(req.ID, repositoryOwnerField, repositoryNameField, "comment_id", "attachment_id")
	if err != nil {
		resp.Diagnostics.AddError("Failed to import issue comment attachment", err.Error())
		return
	}

	commentID, err := strconv.ParseInt(subject, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Failed to import issue comment attachment", err.Error())
		return
	}
	if _, err := strconv.ParseInt(attachmentID, 10, 64); err != nil {
		resp.Diagnostics.AddError("Failed to import issue comment attachment", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(repositoryOwnerField), owner)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(repositoryNameField), repo)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("comment_id"), commentID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), buildFourPartID(owner, repo, subject, attachmentID))...)
}
