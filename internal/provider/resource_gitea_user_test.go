package provider

import (
	"testing"
	"time"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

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
