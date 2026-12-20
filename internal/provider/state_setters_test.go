package provider

import (
	"context"
	"reflect"
	"testing"
	"time"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestSetRepositoryWebhookDataUsesHookFields(t *testing.T) {
	data := GiteaRepositoryWebhookResourceModel{
		Username:            types.StringValue("stale-owner"),
		Name:                types.StringValue("stale-repo"),
		Type:                types.StringValue("stale-type"),
		URL:                 types.StringValue("https://stale.example.com"),
		ContentType:         types.StringValue("form"),
		Events:              stringSliceToListValue(context.Background(), []string{"old"}),
		BranchFilter:        types.StringValue("stale-branch"),
		Active:              types.BoolValue(false),
		Secret:              types.StringValue("sticky-secret"),
		AuthorizationHeader: types.StringValue("old-auth"),
	}

	hook := &gitea.Hook{
		ID:                  17,
		Type:                "discord",
		Config:              map[string]string{"url": "https://api.example.com/hook", "content_type": "json"},
		Events:              []string{"push", "pull_request"},
		BranchFilter:        "feature/*",
		Active:              true,
		AuthorizationHeader: "Bearer updated",
	}

	setRepositoryWebhookData(context.Background(), hook, &data)

	if got := data.ID.ValueString(); got != "17" {
		t.Fatalf("expected id 17, got %q", got)
	}
	if got := data.Type.ValueString(); got != "discord" {
		t.Fatalf("expected type discord, got %q", got)
	}
	if got := data.URL.ValueString(); got != "https://api.example.com/hook" {
		t.Fatalf("expected url from hook config, got %q", got)
	}
	if got := data.ContentType.ValueString(); got != "json" {
		t.Fatalf("expected content_type json, got %q", got)
	}
	if got := listToStringSlice(context.Background(), data.Events); !reflect.DeepEqual(got, []string{"push", "pull_request"}) {
		t.Fatalf("expected events from hook, got %#v", got)
	}
	if got := data.BranchFilter.ValueString(); got != "feature/*" {
		t.Fatalf("expected branch_filter from hook, got %q", got)
	}
	if got := data.Active.ValueBool(); !got {
		t.Fatalf("expected active to be true")
	}
	if got := data.Secret.ValueString(); got != "sticky-secret" {
		t.Fatalf("expected secret to stay sticky, got %q", got)
	}
	if got := data.AuthorizationHeader.ValueString(); got != "Bearer updated" {
		t.Fatalf("expected authorization header from hook, got %q", got)
	}
}

func TestSetRepositoryWebhookDataSlack(t *testing.T) {
	data := GiteaRepositoryWebhookResourceModel{
		Username: types.StringValue("test-owner"),
		Name:     types.StringValue("test-repo"),
		Type:     types.StringValue("slack"),
	}

	hook := &gitea.Hook{
		ID:     42,
		Type:   "slack",
		Events: []string{"push"},
		Config: map[string]string{
			"url":      "https://hooks.slack.com/services/xxx",
			"channel":  "#dev",
			"username": "gitea-bot",
			"icon_url": "https://example.com/icon.png",
			"color":    "#00ff00",
		},
		BranchFilter: "*",
		Active:       true,
	}

	setRepositoryWebhookData(context.Background(), hook, &data)

	if got := data.Channel.ValueString(); got != "#dev" {
		t.Fatalf("expected channel #dev, got %q", got)
	}
	if got := data.SlackUsername.ValueString(); got != "gitea-bot" {
		t.Fatalf("expected slack_username gitea-bot, got %q", got)
	}
	if got := data.IconURL.ValueString(); got != "https://example.com/icon.png" {
		t.Fatalf("expected icon_url https://example.com/icon.png, got %q", got)
	}
	if got := data.Color.ValueString(); got != "#00ff00" {
		t.Fatalf("expected color #00ff00, got %q", got)
	}
}

func TestBuildWebhookConfigMapSlack(t *testing.T) {
	data := GiteaRepositoryWebhookResourceModel{
		Username:      types.StringValue("test-owner"),
		Name:          types.StringValue("test-repo"),
		Type:          types.StringValue("slack"),
		URL:           types.StringValue("https://hooks.slack.com/services/xxx"),
		Channel:       types.StringValue("#general"),
		SlackUsername: types.StringValue("my-bot"),
		IconURL:       types.StringValue("https://example.com/bot.png"),
		Color:         types.StringValue("#ff0000"),
	}

	cfg := buildWebhookConfigMap(context.Background(), data)
	if got := cfg["url"]; got != "https://hooks.slack.com/services/xxx" {
		t.Fatalf("expected url in config map, got %q", got)
	}
	if got := cfg["channel"]; got != "#general" {
		t.Fatalf("expected channel #general in config map, got %q", got)
	}
	if got := cfg["username"]; got != "my-bot" {
		t.Fatalf("expected username my-bot in config map, got %q", got)
	}
	if got := cfg["icon_url"]; got != "https://example.com/bot.png" {
		t.Fatalf("expected icon_url in config map, got %q", got)
	}
	if got := cfg["color"]; got != "#ff0000" {
		t.Fatalf("expected color #ff0000 in config map, got %q", got)
	}
}

func TestSetRepositoryWebhookDataStripsSecretFromConfig(t *testing.T) {
	data := GiteaRepositoryWebhookResourceModel{
		Username: types.StringValue("test-owner"),
		Name:     types.StringValue("test-repo"),
		Type:     types.StringValue("gitea"),
	}

	hook := &gitea.Hook{
		ID:     7,
		Type:   "gitea",
		Events: []string{"push"},
		Config: map[string]string{
			"url":          "https://example.com/hook",
			"content_type": "json",
			"secret":       "top-secret-value",
		},
		BranchFilter: "*",
		Active:       true,
	}

	setRepositoryWebhookData(context.Background(), hook, &data)

	if got := data.Secret.ValueString(); got != "top-secret-value" {
		t.Fatalf("expected secret to be set from hook config, got %q", got)
	}

	config, diags := data.Config.ToMapValue(context.Background())
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if _, ok := config.Elements()["secret"]; ok {
		t.Fatalf("expected secret key to be stripped from config map, but it is present")
	}
	if got := config.Elements()["url"]; got == nil {
		t.Fatalf("expected url to remain in config map")
	}
}

func TestSetRepoResourceDataUsesRepositoryFields(t *testing.T) {
	data := GiteaRepositoryResourceModel{
		Username:                  types.StringValue("stale-owner"),
		Name:                      types.StringValue("stale-name"),
		Description:               types.StringValue("stale-description"),
		Private:                   types.BoolValue(false),
		RepoTemplate:              types.BoolValue(false),
		Mirror:                    types.BoolValue(false),
		HasIssues:                 types.BoolValue(false),
		HasWiki:                   types.BoolValue(false),
		HasPullRequests:           types.BoolValue(false),
		HasProjects:               types.BoolValue(false),
		IgnoreWhitespaceConflicts: types.BoolValue(false),
		AllowMerge:                types.BoolValue(false),
		AllowRebase:               types.BoolValue(false),
		AllowRebaseMerge:          types.BoolValue(false),
		AllowSquash:               types.BoolValue(false),
		Archived:                  types.BoolValue(false),
		AllowManualMerge:          types.BoolValue(false),
		AutodetectManualMerge:     types.BoolValue(false),
		MigrationMirrorInterval:   types.StringValue("0s"),
	}

	repo := &gitea.Repository{
		ID:                        88,
		Owner:                     &gitea.User{UserName: "api-owner"},
		Name:                      "api-name",
		Description:               "api-description",
		FullName:                  "api-owner/api-name",
		Private:                   true,
		Fork:                      true,
		Template:                  true,
		Mirror:                    true,
		Size:                      12,
		HTMLURL:                   "https://gitea.example.com/api-owner/api-name",
		SSHURL:                    "ssh://gitea.example.com/api-owner/api-name.git",
		CloneURL:                  "https://gitea.example.com/api-owner/api-name.git",
		Website:                   "https://example.com",
		Stars:                     4,
		Forks:                     5,
		Watchers:                  6,
		OpenIssues:                7,
		DefaultBranch:             "main",
		Created:                   time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC),
		Updated:                   time.Date(2024, time.March, 4, 5, 6, 7, 0, time.UTC),
		Permissions:               &gitea.Permission{Admin: true, Push: false, Pull: true},
		HasIssues:                 true,
		HasWiki:                   true,
		HasPullRequests:           true,
		HasProjects:               true,
		IgnoreWhitespaceConflicts: true,
		AllowMerge:                true,
		AllowRebase:               false,
		AllowRebaseMerge:          true,
		AllowSquash:               false,
		Archived:                  true,
		MirrorInterval:            "8h0m0s",
		DefaultMergeStyle:         gitea.MergeStyleRebaseMerge,
	}

	setRepoResourceData(repo, &data)

	if got := data.DefaultMergeStyle.ValueString(); got != "rebase-merge" {
		t.Fatalf("expected default_merge_style rebase-merge, got %q", got)
	}
	if got := data.Username.ValueString(); got != "api-owner" {
		t.Fatalf("expected owner api-owner, got %q", got)
	}
	if got := data.Name.ValueString(); got != "api-name" {
		t.Fatalf("expected repo name api-name, got %q", got)
	}
	if got := data.Description.ValueString(); got != "api-description" {
		t.Fatalf("expected description from repo, got %q", got)
	}
	if got := data.RepoTemplate.ValueBool(); !got {
		t.Fatalf("expected template to be true")
	}
	if got := data.Mirror.ValueBool(); !got {
		t.Fatalf("expected mirror to be true")
	}
	if got := data.HasIssues.ValueBool(); !got {
		t.Fatalf("expected has_issues to be true")
	}
	if got := data.HasWiki.ValueBool(); !got {
		t.Fatalf("expected has_wiki to be true")
	}
	if got := data.HasPullRequests.ValueBool(); !got {
		t.Fatalf("expected has_pull_requests to be true")
	}
	if got := data.HasProjects.ValueBool(); !got {
		t.Fatalf("expected has_projects to be true")
	}
	if got := data.IgnoreWhitespaceConflicts.ValueBool(); !got {
		t.Fatalf("expected ignore_whitespace_conflicts to be true")
	}
	if got := data.AllowMerge.ValueBool(); !got {
		t.Fatalf("expected allow_merge_commits to be true")
	}
	if got := data.AllowRebase.ValueBool(); got {
		t.Fatalf("expected allow_rebase to be false")
	}
	if got := data.AllowRebaseMerge.ValueBool(); !got {
		t.Fatalf("expected allow_rebase_explicit to be true")
	}
	if got := data.AllowSquash.ValueBool(); got {
		t.Fatalf("expected allow_squash_merge to be false")
	}
	if got := data.Archived.ValueBool(); !got {
		t.Fatalf("expected archived to be true")
	}
	if got := data.MigrationMirrorInterval.ValueString(); got != "8h0m0s" {
		t.Fatalf("expected mirror interval from repo, got %q", got)
	}
	if got := data.PermissionAdmin.ValueBool(); !got {
		t.Fatalf("expected permission_admin to be true")
	}
	if got := data.PermissionPull.ValueBool(); !got {
		t.Fatalf("expected permission_pull to be true")
	}
	if got := data.AllowManualMerge.ValueBool(); got {
		t.Fatalf("expected allow_manual_merge to remain sticky false")
	}
	if got := data.AutodetectManualMerge.ValueBool(); got {
		t.Fatalf("expected autodetect_manual_merge to remain sticky false")
	}
}

func TestSetUserResourceDataUsesUserFields(t *testing.T) {
	data := GiteaUserResourceModel{
		LoginName:           types.StringValue("stale-login"),
		Email:               types.StringValue("stale@example.com"),
		FullName:            types.StringValue("stale full"),
		MustChangePassword:  types.BoolValue(true),
		SendNotification:    types.BoolValue(false),
		Visibility:          types.StringValue("public"),
		Description:         types.StringValue("stale-description"),
		Location:            types.StringValue("stale-location"),
		Active:              types.BoolValue(false),
		AllowGitHook:        types.BoolValue(true),
		AllowLocalImport:    types.BoolValue(true),
		MaxRepoCreation:     types.Int64Value(7),
		ProhibitLogin:       types.BoolValue(false),
		AllowCreateOrgs:     types.BoolValue(true),
		Restricted:          types.BoolValue(false),
		ForcePasswordChange: types.BoolValue(true),
	}

	user := &gitea.User{
		ID:            99,
		UserName:      "api-user",
		LoginName:     "api-login",
		FullName:      "API User",
		Email:         "api@example.com",
		AvatarURL:     "https://gitea.example.com/avatar.png",
		Language:      "en-US",
		IsAdmin:       true,
		LastLogin:     time.Date(2024, time.February, 3, 4, 5, 6, 0, time.UTC),
		Created:       time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC),
		Restricted:    true,
		IsActive:      true,
		ProhibitLogin: true,
		Location:      "Toronto",
		Description:   "API description",
		Visibility:    gitea.VisibleTypePrivate,
	}

	setUserResourceData(user, &data)

	if got := data.Username.ValueString(); got != "api-user" {
		t.Fatalf("expected username api-user, got %q", got)
	}
	if got := data.LoginName.ValueString(); got != "api-login" {
		t.Fatalf("expected login_name api-login, got %q", got)
	}
	if got := data.Email.ValueString(); got != "api@example.com" {
		t.Fatalf("expected email api@example.com, got %q", got)
	}
	if got := data.FullName.ValueString(); got != "API User" {
		t.Fatalf("expected full_name API User, got %q", got)
	}
	if got := data.Description.ValueString(); got != "API description" {
		t.Fatalf("expected description from user, got %q", got)
	}
	if got := data.Location.ValueString(); got != "Toronto" {
		t.Fatalf("expected location Toronto, got %q", got)
	}
	if got := data.Visibility.ValueString(); got != string(gitea.VisibleTypePrivate) {
		t.Fatalf("expected visibility private, got %q", got)
	}
	if got := data.Active.ValueBool(); !got {
		t.Fatalf("expected active to be true")
	}
	if got := data.ProhibitLogin.ValueBool(); !got {
		t.Fatalf("expected prohibit_login to be true")
	}
	if got := data.Restricted.ValueBool(); !got {
		t.Fatalf("expected restricted to be true")
	}
	if got := data.AllowGitHook.ValueBool(); !got {
		t.Fatalf("expected allow_git_hook to remain sticky true")
	}
	if got := data.AllowLocalImport.ValueBool(); !got {
		t.Fatalf("expected allow_import_local to remain sticky true")
	}
	if got := data.MaxRepoCreation.ValueInt64(); got != 7 {
		t.Fatalf("expected max_repo_creation to remain sticky 7, got %d", got)
	}
	if got := data.AllowCreateOrgs.ValueBool(); !got {
		t.Fatalf("expected allow_create_organization to remain sticky true")
	}
	if got := data.ForcePasswordChange.ValueBool(); !got {
		t.Fatalf("expected force_password_change to remain sticky true")
	}
}

func TestSetTeamResourceDataUsesTeamFields(t *testing.T) {
	unitsMap, _ := types.MapValue(types.StringType, map[string]attr.Value{"repo.code": types.StringValue("read")})

	data := GiteaTeamResourceModel{
		Organisation:           types.StringValue("stale-org"),
		Name:                   types.StringValue("stale-team"),
		Description:            types.StringValue("stale-description"),
		Permission:             types.StringValue("read"),
		CanCreateRepos:         types.BoolValue(true),
		IncludeAllRepositories: types.BoolValue(false),
		Units:                  types.StringValue("stale-units"),
		UnitsMap:               unitsMap,
		Repositories:           stringSliceToListValue(context.Background(), []string{"stale"}),
	}

	team := &gitea.Team{
		ID:                      21,
		Name:                    "api-team",
		Description:             "api-description",
		Organization:            &gitea.Organization{Name: "api-org"},
		Permission:              gitea.AccessModeAdmin,
		CanCreateOrgRepo:        false,
		IncludesAllRepositories: true,
		Units: []gitea.RepoUnitType{
			gitea.RepoUnitCode,
			gitea.RepoUnitProjects,
		},
		UnitsMap: map[string]string{
			"repo.code": "write",
		},
	}

	setTeamResourceData(context.Background(), team, []string{"zeta", "alpha"}, &data)

	if got := data.Organisation.ValueString(); got != "api-org" {
		t.Fatalf("expected organisation api-org, got %q", got)
	}
	if got := data.Name.ValueString(); got != "api-team" {
		t.Fatalf("expected team name api-team, got %q", got)
	}
	if got := data.Description.ValueString(); got != "api-description" {
		t.Fatalf("expected description from team, got %q", got)
	}
	if got := data.Permission.ValueString(); got != string(gitea.AccessModeAdmin) {
		t.Fatalf("expected permission admin, got %q", got)
	}
	if got := data.CanCreateRepos.ValueBool(); got {
		t.Fatalf("expected can_create_repos to be false")
	}
	if got := data.IncludeAllRepositories.ValueBool(); !got {
		t.Fatalf("expected include_all_repositories to be true")
	}
	if got := data.Units.ValueString(); got != "[repo.code repo.projects]" {
		t.Fatalf("expected units from team, got %q", got)
	}

	gotUnitsMap := data.UnitsMap
	if gotUnitsMap.IsNull() {
		t.Fatal("expected units_map to be set")
	}
	codeValue, ok := gotUnitsMap.Elements()["repo.code"].(types.String)
	if !ok {
		t.Fatal("expected units_map['repo.code'] to be a string value")
	}
	if gotPermission := codeValue.ValueString(); gotPermission != "write" {
		t.Fatalf("expected units_map['repo.code'] to be 'write', got %q", gotPermission)
	}

	if got := listToStringSlice(context.Background(), data.Repositories); !reflect.DeepEqual(got, []string{"alpha", "zeta"}) {
		t.Fatalf("expected repositories from API and sorted, got %#v", got)
	}
}

func TestNormalizeLegacyTimestamp(t *testing.T) {
	tests := map[string]string{
		"2006-01-02 15:04:05 +0000 UTC": "2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05Z":          "2006-01-02T15:04:05Z",
		"":                              "",
	}

	for input, expected := range tests {
		got := normalizeLegacyTimestamp(types.StringValue(input)).ValueString()
		if got != expected {
			t.Fatalf("normalizeLegacyTimestamp(%q) = %q, expected %q", input, got, expected)
		}
	}
}
