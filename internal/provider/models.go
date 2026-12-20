package provider

import (
	"context"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type userModel struct {
	ID        types.Int64  `tfsdk:"id"`
	Username  types.String `tfsdk:"username"`
	FullName  types.String `tfsdk:"full_name"`
	Email     types.String `tfsdk:"email"`
	AvatarURL types.String `tfsdk:"avatar_url"`
}

var userModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":         types.Int64Type,
	"username":   types.StringType,
	"full_name":  types.StringType,
	"email":      types.StringType,
	"avatar_url": types.StringType,
}}

type attachmentModel struct {
	ID            types.Int64  `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	Size          types.Int64  `tfsdk:"size"`
	DownloadCount types.Int64  `tfsdk:"download_count"`
	CreatedAt     types.String `tfsdk:"created_at"`
	UUID          types.String `tfsdk:"uuid"`
	DownloadURL   types.String `tfsdk:"download_url"`
}

var attachmentModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":             types.Int64Type,
	"name":           types.StringType,
	"size":           types.Int64Type,
	"download_count": types.Int64Type,
	"created_at":     types.StringType,
	"uuid":           types.StringType,
	"download_url":   types.StringType,
}}

type contactLinkModel struct {
	Name  types.String `tfsdk:"name"`
	URL   types.String `tfsdk:"url"`
	About types.String `tfsdk:"about"`
}

var contactLinkModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"name":  types.StringType,
	"url":   types.StringType,
	"about": types.StringType,
}}

type runnerLabelModel struct {
	ID   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
	Type types.String `tfsdk:"type"`
}

var runnerLabelModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":   types.Int64Type,
	"name": types.StringType,
	"type": types.StringType,
}}

type runnerModel struct {
	ID        types.Int64  `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Status    types.String `tfsdk:"status"`
	Busy      types.Bool   `tfsdk:"busy"`
	Disabled  types.Bool   `tfsdk:"disabled"`
	Ephemeral types.Bool   `tfsdk:"ephemeral"`
	Labels    types.List   `tfsdk:"labels"`
}

var runnerModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":        types.Int64Type,
	"name":      types.StringType,
	"status":    types.StringType,
	"busy":      types.BoolType,
	"disabled":  types.BoolType,
	"ephemeral": types.BoolType,
	"labels":    types.ListType{ElemType: runnerLabelModelType},
}}

type workflowRunModel struct {
	ID           types.Int64  `tfsdk:"id"`
	DisplayTitle types.String `tfsdk:"display_title"`
	Event        types.String `tfsdk:"event"`
	HeadBranch   types.String `tfsdk:"head_branch"`
	HeadSha      types.String `tfsdk:"head_sha"`
	Path         types.String `tfsdk:"path"`
	RunAttempt   types.Int64  `tfsdk:"run_attempt"`
	RunNumber    types.Int64  `tfsdk:"run_number"`
	Status       types.String `tfsdk:"status"`
	Conclusion   types.String `tfsdk:"conclusion"`
	URL          types.String `tfsdk:"url"`
	HTMLURL      types.String `tfsdk:"html_url"`
	StartedAt    types.String `tfsdk:"started_at"`
	CompletedAt  types.String `tfsdk:"completed_at"`
}

var workflowRunModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":            types.Int64Type,
	"display_title": types.StringType,
	"event":         types.StringType,
	"head_branch":   types.StringType,
	"head_sha":      types.StringType,
	"path":          types.StringType,
	"run_attempt":   types.Int64Type,
	"run_number":    types.Int64Type,
	"status":        types.StringType,
	"conclusion":    types.StringType,
	"url":           types.StringType,
	"html_url":      types.StringType,
	"started_at":    types.StringType,
	"completed_at":  types.StringType,
}}

type workflowJobStepModel struct {
	Name        types.String `tfsdk:"name"`
	Number      types.Int64  `tfsdk:"number"`
	Status      types.String `tfsdk:"status"`
	Conclusion  types.String `tfsdk:"conclusion"`
	StartedAt   types.String `tfsdk:"started_at"`
	CompletedAt types.String `tfsdk:"completed_at"`
}

var workflowJobStepModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"name":         types.StringType,
	"number":       types.Int64Type,
	"status":       types.StringType,
	"conclusion":   types.StringType,
	"started_at":   types.StringType,
	"completed_at": types.StringType,
}}

type workflowJobModel struct {
	ID          types.Int64  `tfsdk:"id"`
	RunID       types.Int64  `tfsdk:"run_id"`
	RunURL      types.String `tfsdk:"run_url"`
	RunAttempt  types.Int64  `tfsdk:"run_attempt"`
	Name        types.String `tfsdk:"name"`
	HeadBranch  types.String `tfsdk:"head_branch"`
	HeadSha     types.String `tfsdk:"head_sha"`
	Status      types.String `tfsdk:"status"`
	Conclusion  types.String `tfsdk:"conclusion"`
	URL         types.String `tfsdk:"url"`
	HTMLURL     types.String `tfsdk:"html_url"`
	CreatedAt   types.String `tfsdk:"created_at"`
	StartedAt   types.String `tfsdk:"started_at"`
	CompletedAt types.String `tfsdk:"completed_at"`
	RunnerID    types.Int64  `tfsdk:"runner_id"`
	RunnerName  types.String `tfsdk:"runner_name"`
	Labels      types.List   `tfsdk:"labels"`
	Steps       types.List   `tfsdk:"steps"`
}

var workflowJobModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":           types.Int64Type,
	"run_id":       types.Int64Type,
	"run_url":      types.StringType,
	"run_attempt":  types.Int64Type,
	"name":         types.StringType,
	"head_branch":  types.StringType,
	"head_sha":     types.StringType,
	"status":       types.StringType,
	"conclusion":   types.StringType,
	"url":          types.StringType,
	"html_url":     types.StringType,
	"created_at":   types.StringType,
	"started_at":   types.StringType,
	"completed_at": types.StringType,
	"runner_id":    types.Int64Type,
	"runner_name":  types.StringType,
	"labels":       types.ListType{ElemType: types.StringType},
	"steps":        types.ListType{ElemType: workflowJobStepModelType},
}}

type workflowModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Path      types.String `tfsdk:"path"`
	State     types.String `tfsdk:"state"`
	CreatedAt types.String `tfsdk:"created_at"`
	UpdatedAt types.String `tfsdk:"updated_at"`
	URL       types.String `tfsdk:"url"`
	HTMLURL   types.String `tfsdk:"html_url"`
	BadgeURL  types.String `tfsdk:"badge_url"`
	DeletedAt types.String `tfsdk:"deleted_at"`
}

var workflowModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":         types.StringType,
	"name":       types.StringType,
	"path":       types.StringType,
	"state":      types.StringType,
	"created_at": types.StringType,
	"updated_at": types.StringType,
	"url":        types.StringType,
	"html_url":   types.StringType,
	"badge_url":  types.StringType,
	"deleted_at": types.StringType,
}}

type artifactModel struct {
	ID                 types.Int64  `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	SizeInBytes        types.Int64  `tfsdk:"size_in_bytes"`
	URL                types.String `tfsdk:"url"`
	ArchiveDownloadURL types.String `tfsdk:"archive_download_url"`
	Expired            types.Bool   `tfsdk:"expired"`
	WorkflowRunID      types.Int64  `tfsdk:"workflow_run_id"`
	CreatedAt          types.String `tfsdk:"created_at"`
	UpdatedAt          types.String `tfsdk:"updated_at"`
	ExpiresAt          types.String `tfsdk:"expires_at"`
}

var artifactModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":                   types.Int64Type,
	"name":                 types.StringType,
	"size_in_bytes":        types.Int64Type,
	"url":                  types.StringType,
	"archive_download_url": types.StringType,
	"expired":              types.BoolType,
	"workflow_run_id":      types.Int64Type,
	"created_at":           types.StringType,
	"updated_at":           types.StringType,
	"expires_at":           types.StringType,
}}

type contentModel struct {
	Name              types.String `tfsdk:"name"`
	Path              types.String `tfsdk:"path"`
	SHA               types.String `tfsdk:"sha"`
	Type              types.String `tfsdk:"type"`
	Size              types.Int64  `tfsdk:"size"`
	LastCommitSHA     types.String `tfsdk:"last_commit_sha"`
	LastCommitMessage types.String `tfsdk:"last_commit_message"`
	LastCommitterDate types.String `tfsdk:"last_committer_date"`
	LastAuthorDate    types.String `tfsdk:"last_author_date"`
	Encoding          types.String `tfsdk:"encoding"`
	Content           types.String `tfsdk:"content"`
	Target            types.String `tfsdk:"target"`
	URL               types.String `tfsdk:"url"`
	HTMLURL           types.String `tfsdk:"html_url"`
	GitURL            types.String `tfsdk:"git_url"`
	DownloadURL       types.String `tfsdk:"download_url"`
	SubmoduleGitURL   types.String `tfsdk:"submodule_git_url"`
	LfsOid            types.String `tfsdk:"lfs_oid"`
	LfsSize           types.Int64  `tfsdk:"lfs_size"`
}

var contentModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"name":                types.StringType,
	"path":                types.StringType,
	"sha":                 types.StringType,
	"type":                types.StringType,
	"size":                types.Int64Type,
	"last_commit_sha":     types.StringType,
	"last_commit_message": types.StringType,
	"last_committer_date": types.StringType,
	"last_author_date":    types.StringType,
	"encoding":            types.StringType,
	"content":             types.StringType,
	"target":              types.StringType,
	"url":                 types.StringType,
	"html_url":            types.StringType,
	"git_url":             types.StringType,
	"download_url":        types.StringType,
	"submodule_git_url":   types.StringType,
	"lfs_oid":             types.StringType,
	"lfs_size":            types.Int64Type,
}}

type packageVersionModel struct {
	ID         types.Int64  `tfsdk:"id"`
	Owner      types.String `tfsdk:"owner"`
	Repository types.String `tfsdk:"repository"`
	Creator    types.String `tfsdk:"creator"`
	Type       types.String `tfsdk:"type"`
	Name       types.String `tfsdk:"name"`
	Version    types.String `tfsdk:"version"`
	HTMLURL    types.String `tfsdk:"html_url"`
	CreatedAt  types.String `tfsdk:"created_at"`
}

var packageVersionModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":         types.Int64Type,
	"owner":      types.StringType,
	"repository": types.StringType,
	"creator":    types.StringType,
	"type":       types.StringType,
	"name":       types.StringType,
	"version":    types.StringType,
	"html_url":   types.StringType,
	"created_at": types.StringType,
}}

type pullRequestModel struct {
	ID          types.Int64  `tfsdk:"id"`
	Index       types.Int64  `tfsdk:"index"`
	Title       types.String `tfsdk:"title"`
	Body        types.String `tfsdk:"body"`
	State       types.String `tfsdk:"state"`
	Draft       types.Bool   `tfsdk:"draft"`
	IsLocked    types.Bool   `tfsdk:"is_locked"`
	Comments    types.Int64  `tfsdk:"comments"`
	HTMLURL     types.String `tfsdk:"html_url"`
	DiffURL     types.String `tfsdk:"diff_url"`
	PatchURL    types.String `tfsdk:"patch_url"`
	Mergeable   types.Bool   `tfsdk:"mergeable"`
	HasMerged   types.Bool   `tfsdk:"has_merged"`
	BaseRef     types.String `tfsdk:"base_ref"`
	HeadRef     types.String `tfsdk:"head_ref"`
	MergeBase   types.String `tfsdk:"merge_base"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	ClosedAt    types.String `tfsdk:"closed_at"`
	MergedAt    types.String `tfsdk:"merged_at"`
	MergeCommit types.String `tfsdk:"merge_commit"`
}

var pullRequestModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":           types.Int64Type,
	"index":        types.Int64Type,
	"title":        types.StringType,
	"body":         types.StringType,
	"state":        types.StringType,
	"draft":        types.BoolType,
	"is_locked":    types.BoolType,
	"comments":     types.Int64Type,
	"html_url":     types.StringType,
	"diff_url":     types.StringType,
	"patch_url":    types.StringType,
	"mergeable":    types.BoolType,
	"has_merged":   types.BoolType,
	"base_ref":     types.StringType,
	"head_ref":     types.StringType,
	"merge_base":   types.StringType,
	"created_at":   types.StringType,
	"updated_at":   types.StringType,
	"closed_at":    types.StringType,
	"merged_at":    types.StringType,
	"merge_commit": types.StringType,
}}

type repositoryModel struct {
	ID            types.Int64  `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	FullName      types.String `tfsdk:"full_name"`
	Description   types.String `tfsdk:"description"`
	Private       types.Bool   `tfsdk:"private"`
	Fork          types.Bool   `tfsdk:"fork"`
	Mirror        types.Bool   `tfsdk:"mirror"`
	Size          types.Int64  `tfsdk:"size"`
	HTMLURL       types.String `tfsdk:"html_url"`
	SSHURL        types.String `tfsdk:"ssh_url"`
	CloneURL      types.String `tfsdk:"clone_url"`
	Website       types.String `tfsdk:"website"`
	Stars         types.Int64  `tfsdk:"stars"`
	Forks         types.Int64  `tfsdk:"forks"`
	Watchers      types.Int64  `tfsdk:"watchers"`
	OpenIssues    types.Int64  `tfsdk:"open_issues"`
	DefaultBranch types.String `tfsdk:"default_branch"`
	Archived      types.Bool   `tfsdk:"archived"`
	Created       types.String `tfsdk:"created"`
	Updated       types.String `tfsdk:"updated"`
}

var repositoryModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":             types.Int64Type,
	"name":           types.StringType,
	"full_name":      types.StringType,
	"description":    types.StringType,
	"private":        types.BoolType,
	"fork":           types.BoolType,
	"mirror":         types.BoolType,
	"size":           types.Int64Type,
	"html_url":       types.StringType,
	"ssh_url":        types.StringType,
	"clone_url":      types.StringType,
	"website":        types.StringType,
	"stars":          types.Int64Type,
	"forks":          types.Int64Type,
	"watchers":       types.Int64Type,
	"open_issues":    types.Int64Type,
	"default_branch": types.StringType,
	"archived":       types.BoolType,
	"created":        types.StringType,
	"updated":        types.StringType,
}}

type teamModel struct {
	ID                     types.Int64  `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Description            types.String `tfsdk:"description"`
	Permission             types.String `tfsdk:"permission"`
	CanCreateRepos         types.Bool   `tfsdk:"can_create_repos"`
	IncludeAllRepositories types.Bool   `tfsdk:"include_all_repositories"`
	Units                  types.List   `tfsdk:"units"`
}

var teamModelType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":                       types.Int64Type,
	"name":                     types.StringType,
	"description":              types.StringType,
	"permission":               types.StringType,
	"can_create_repos":         types.BoolType,
	"include_all_repositories": types.BoolType,
	"units":                    types.ListType{ElemType: types.StringType},
}}

func flattenUsers(users []*gitea.User) []userModel {
	result := make([]userModel, 0, len(users))

	for _, user := range users {
		if user == nil {
			continue
		}

		result = append(result, userModel{
			ID:        types.Int64Value(user.ID),
			Username:  types.StringValue(user.UserName),
			FullName:  types.StringValue(user.FullName),
			Email:     types.StringValue(user.Email),
			AvatarURL: types.StringValue(user.AvatarURL),
		})
	}

	return result
}

func flattenAttachments(items []*gitea.Attachment) []attachmentModel {
	result := make([]attachmentModel, 0, len(items))

	for _, item := range items {
		if item == nil {
			continue
		}

		result = append(result, attachmentModel{
			ID:            types.Int64Value(item.ID),
			Name:          types.StringValue(item.Name),
			Size:          types.Int64Value(item.Size),
			DownloadCount: types.Int64Value(item.DownloadCount),
			CreatedAt:     types.StringValue(timeToString(item.Created)),
			UUID:          types.StringValue(item.UUID),
			DownloadURL:   types.StringValue(item.DownloadURL),
		})
	}

	return result
}

func flattenContactLinks(links []gitea.IssueConfigContactLink) []contactLinkModel {
	result := make([]contactLinkModel, 0, len(links))

	for _, link := range links {
		result = append(result, contactLinkModel{
			Name:  types.StringValue(link.Name),
			URL:   types.StringValue(link.URL),
			About: types.StringValue(link.About),
		})
	}

	return result
}

func flattenActionRunners(ctx context.Context, items []*gitea.ActionRunner) []runnerModel {
	result := make([]runnerModel, 0, len(items))

	for _, item := range items {
		if item == nil {
			continue
		}

		labels := make([]runnerLabelModel, 0, len(item.Labels))

		for _, label := range item.Labels {
			if label == nil {
				continue
			}

			labels = append(labels, runnerLabelModel{
				ID:   types.Int64Value(label.ID),
				Name: types.StringValue(label.Name),
				Type: types.StringValue(label.Type),
			})
		}

		labelsList, _ := types.ListValueFrom(ctx, runnerLabelModelType, labels)

		result = append(result, runnerModel{
			ID:        types.Int64Value(item.ID),
			Name:      types.StringValue(item.Name),
			Status:    types.StringValue(item.Status),
			Busy:      types.BoolValue(item.Busy),
			Disabled:  types.BoolValue(item.Disabled),
			Ephemeral: types.BoolValue(item.Ephemeral),
			Labels:    labelsList,
		})
	}

	return result
}

func flattenActionRuns(items []*gitea.ActionWorkflowRun) []workflowRunModel {
	result := make([]workflowRunModel, 0, len(items))

	for _, item := range items {
		if item == nil {
			continue
		}

		result = append(result, workflowRunModel{
			ID:           types.Int64Value(item.ID),
			DisplayTitle: types.StringValue(item.DisplayTitle),
			Event:        types.StringValue(item.Event),
			HeadBranch:   types.StringValue(item.HeadBranch),
			HeadSha:      types.StringValue(item.HeadSha),
			Path:         types.StringValue(item.Path),
			RunAttempt:   types.Int64Value(item.RunAttempt),
			RunNumber:    types.Int64Value(item.RunNumber),
			Status:       types.StringValue(item.Status),
			Conclusion:   types.StringValue(item.Conclusion),
			URL:          types.StringValue(item.URL),
			HTMLURL:      types.StringValue(item.HTMLURL),
			StartedAt:    types.StringValue(timeToString(item.StartedAt)),
			CompletedAt:  types.StringValue(timeToString(item.CompletedAt)),
		})
	}

	return result
}

func flattenActionJobs(ctx context.Context, items []*gitea.ActionWorkflowJob) []workflowJobModel {
	result := make([]workflowJobModel, 0, len(items))

	for _, item := range items {
		if item == nil {
			continue
		}

		steps := make([]workflowJobStepModel, 0, len(item.Steps))

		for _, step := range item.Steps {
			if step == nil {
				continue
			}

			steps = append(steps, workflowJobStepModel{
				Name:        types.StringValue(step.Name),
				Number:      types.Int64Value(step.Number),
				Status:      types.StringValue(step.Status),
				Conclusion:  types.StringValue(step.Conclusion),
				StartedAt:   types.StringValue(timeToString(step.StartedAt)),
				CompletedAt: types.StringValue(timeToString(step.CompletedAt)),
			})
		}

		stepsList, _ := types.ListValueFrom(ctx, workflowJobStepModelType, steps)
		labelsList, _ := types.ListValueFrom(ctx, types.StringType, item.Labels)

		result = append(result, workflowJobModel{
			ID:          types.Int64Value(item.ID),
			RunID:       types.Int64Value(item.RunID),
			RunURL:      types.StringValue(item.RunURL),
			RunAttempt:  types.Int64Value(item.RunAttempt),
			Name:        types.StringValue(item.Name),
			HeadBranch:  types.StringValue(item.HeadBranch),
			HeadSha:     types.StringValue(item.HeadSha),
			Status:      types.StringValue(item.Status),
			Conclusion:  types.StringValue(item.Conclusion),
			URL:         types.StringValue(item.URL),
			HTMLURL:     types.StringValue(item.HTMLURL),
			CreatedAt:   types.StringValue(timeToString(item.CreatedAt)),
			StartedAt:   types.StringValue(timeToString(item.StartedAt)),
			CompletedAt: types.StringValue(timeToString(item.CompletedAt)),
			RunnerID:    types.Int64Value(item.RunnerID),
			RunnerName:  types.StringValue(item.RunnerName),
			Labels:      labelsList,
			Steps:       stepsList,
		})
	}

	return result
}

func flattenActionWorkflows(items []*gitea.ActionWorkflow) []workflowModel {
	result := make([]workflowModel, 0, len(items))

	for _, item := range items {
		if item == nil {
			continue
		}

		result = append(result, workflowModel{
			ID:        types.StringValue(item.ID),
			Name:      types.StringValue(item.Name),
			Path:      types.StringValue(item.Path),
			State:     types.StringValue(item.State),
			CreatedAt: types.StringValue(timeToString(item.CreatedAt)),
			UpdatedAt: types.StringValue(timeToString(item.UpdatedAt)),
			URL:       types.StringValue(item.URL),
			HTMLURL:   types.StringValue(item.HTMLURL),
			BadgeURL:  types.StringValue(item.BadgeURL),
			DeletedAt: types.StringValue(timeToString(item.DeletedAt)),
		})
	}

	return result
}

func flattenActionArtifacts(items []*gitea.ActionArtifact) []artifactModel {
	result := make([]artifactModel, 0, len(items))

	for _, item := range items {
		if item == nil {
			continue
		}

		runID := int64(0)
		if item.WorkflowRun != nil {
			runID = item.WorkflowRun.ID
		}

		result = append(result, artifactModel{
			ID:                 types.Int64Value(item.ID),
			Name:               types.StringValue(item.Name),
			SizeInBytes:        types.Int64Value(item.SizeInBytes),
			URL:                types.StringValue(item.URL),
			ArchiveDownloadURL: types.StringValue(item.ArchiveDownloadURL),
			Expired:            types.BoolValue(item.Expired),
			WorkflowRunID:      types.Int64Value(runID),
			CreatedAt:          types.StringValue(timeToString(item.CreatedAt)),
			UpdatedAt:          types.StringValue(timeToString(item.UpdatedAt)),
			ExpiresAt:          types.StringValue(timeToString(item.ExpiresAt)),
		})
	}

	return result
}

func flattenPackageVersions(items []*gitea.Package) []packageVersionModel {
	result := make([]packageVersionModel, 0, len(items))

	for _, item := range items {
		if item == nil {
			continue
		}

		owner := ""
		if item.Owner != nil {
			owner = item.Owner.UserName
		}

		creator := ""
		if item.Creator != nil {
			creator = item.Creator.UserName
		}

		repository := ""
		if item.Repository != nil {
			repository = item.Repository.FullName
		}

		result = append(result, packageVersionModel{
			ID:         types.Int64Value(item.ID),
			Owner:      types.StringValue(owner),
			Repository: types.StringValue(repository),
			Creator:    types.StringValue(creator),
			Type:       types.StringValue(item.Type),
			Name:       types.StringValue(item.Name),
			Version:    types.StringValue(item.Version),
			HTMLURL:    types.StringValue(item.HTMLURL),
			CreatedAt:  types.StringValue(timeToString(item.CreatedAt)),
		})
	}

	return result
}

func flattenContents(items []*gitea.ContentsResponse) []contentModel {
	result := make([]contentModel, 0, len(items))

	for _, item := range items {
		if item == nil {
			continue
		}

		result = append(result, contentModel{
			Name:              types.StringValue(item.Name),
			Path:              types.StringValue(item.Path),
			SHA:               types.StringValue(item.SHA),
			Type:              types.StringValue(item.Type),
			Size:              types.Int64Value(item.Size),
			LastCommitSHA:     types.StringValue(derefString(item.LastCommitSha)),
			LastCommitMessage: types.StringValue(derefString(item.LastCommitMessage)),
			LastCommitterDate: types.StringValue(timePtrToString(item.LastCommitterDate)),
			LastAuthorDate:    types.StringValue(timePtrToString(item.LastAuthorDate)),
			Encoding:          types.StringValue(derefString(item.Encoding)),
			Content:           types.StringValue(derefString(item.Content)),
			Target:            types.StringValue(derefString(item.Target)),
			URL:               types.StringValue(derefString(item.URL)),
			HTMLURL:           types.StringValue(derefString(item.HTMLURL)),
			GitURL:            types.StringValue(derefString(item.GitURL)),
			DownloadURL:       types.StringValue(derefString(item.DownloadURL)),
			SubmoduleGitURL:   types.StringValue(derefString(item.SubmoduleGitURL)),
			LfsOid:            types.StringValue(derefString(item.LfsOid)),
			LfsSize:           types.Int64Value(int64(derefInt64(item.LfsSize))),
		})
	}

	return result
}

func flattenPullRequest(pr *gitea.PullRequest) pullRequestModel {
	if pr == nil {
		return pullRequestModel{}
	}

	baseRef := ""
	if pr.Base != nil {
		baseRef = pr.Base.Ref
	}

	headRef := ""
	if pr.Head != nil {
		headRef = pr.Head.Ref
	}

	return pullRequestModel{
		ID:          types.Int64Value(pr.ID),
		Index:       types.Int64Value(pr.Index),
		Title:       types.StringValue(pr.Title),
		Body:        types.StringValue(pr.Body),
		State:       types.StringValue(string(pr.State)),
		Draft:       types.BoolValue(pr.Draft),
		IsLocked:    types.BoolValue(pr.IsLocked),
		Comments:    types.Int64Value(int64(pr.Comments)),
		HTMLURL:     types.StringValue(pr.HTMLURL),
		DiffURL:     types.StringValue(pr.DiffURL),
		PatchURL:    types.StringValue(pr.PatchURL),
		Mergeable:   types.BoolValue(pr.Mergeable),
		HasMerged:   types.BoolValue(pr.HasMerged),
		BaseRef:     types.StringValue(baseRef),
		HeadRef:     types.StringValue(headRef),
		MergeBase:   types.StringValue(pr.MergeBase),
		CreatedAt:   types.StringValue(timePtrToString(pr.Created)),
		UpdatedAt:   types.StringValue(timePtrToString(pr.Updated)),
		ClosedAt:    types.StringValue(timePtrToString(pr.Closed)),
		MergedAt:    types.StringValue(timePtrToString(pr.Merged)),
		MergeCommit: types.StringValue(derefString(pr.MergedCommitID)),
	}
}

func usersListValue(ctx context.Context, users []*gitea.User) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, userModelType, flattenUsers(users))
}

func attachmentsListValue(ctx context.Context, items []*gitea.Attachment) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, attachmentModelType, flattenAttachments(items))
}

func contactLinksListValue(ctx context.Context, links []gitea.IssueConfigContactLink) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, contactLinkModelType, flattenContactLinks(links))
}

func runnersListValue(ctx context.Context, items []*gitea.ActionRunner) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, runnerModelType, flattenActionRunners(ctx, items))
}

func workflowRunsListValue(ctx context.Context, items []*gitea.ActionWorkflowRun) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, workflowRunModelType, flattenActionRuns(items))
}

func jobsListValue(ctx context.Context, items []*gitea.ActionWorkflowJob) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, workflowJobModelType, flattenActionJobs(ctx, items))
}

func workflowsListValue(ctx context.Context, items []*gitea.ActionWorkflow) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, workflowModelType, flattenActionWorkflows(items))
}

func artifactsListValue(ctx context.Context, items []*gitea.ActionArtifact) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, artifactModelType, flattenActionArtifacts(items))
}

func contentsListValue(ctx context.Context, items []*gitea.ContentsResponse) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, contentModelType, flattenContents(items))
}

func packageVersionsListValue(ctx context.Context, items []*gitea.Package) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, packageVersionModelType, flattenPackageVersions(items))
}
