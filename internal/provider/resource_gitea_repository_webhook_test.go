package provider

import (
	"context"
	"reflect"
	"testing"

	"code.gitea.io/sdk/gitea"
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
