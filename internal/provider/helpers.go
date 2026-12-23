package provider

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// errNotFound signals that the remote resource no longer exists and should be
// removed from state.
var errNotFound = errors.New("resource not found")

const (
	actionScopeField     = "scope"
	actionOrgField       = "org"
	sourcePathField      = "source_path"
	repositoryOwnerField = "repository_owner"
	repositoryNameField  = "repository"
	workflowIDField      = "workflow_id"
	runIDField           = "run_id"
	createdAtField       = "created_at"
	updatedAtField       = "updated_at"
)

const (
	actionScopeAdmin = "admin"
	actionScopeUser  = "user"
	actionScopeOrg   = "org"
	actionScopeRepo  = "repo"
)

type actionScopeConfig struct {
	Scope string
	Org   string
	Owner string
	Repo  string
}

func resolveActionScope(scope, org, owner, repo string) (actionScopeConfig, error) {
	scope = strings.ToLower(strings.TrimSpace(scope))

	cfg := actionScopeConfig{
		Scope: scope,
		Org:   strings.TrimSpace(org),
		Owner: strings.TrimSpace(owner),
		Repo:  strings.TrimSpace(repo),
	}

	switch scope {
	case actionScopeAdmin, actionScopeUser:
		if cfg.Org != "" || cfg.Owner != "" || cfg.Repo != "" {
			return cfg, fmt.Errorf("scope %q does not accept org or repository fields", scope)
		}
	case actionScopeOrg:
		if cfg.Org == "" {
			return cfg, fmt.Errorf("org must be set when scope = %q", actionScopeOrg)
		}
		if cfg.Owner != "" || cfg.Repo != "" {
			return cfg, fmt.Errorf("scope %q does not accept repository fields", actionScopeOrg)
		}
	case actionScopeRepo:
		if cfg.Owner == "" || cfg.Repo == "" {
			return cfg, fmt.Errorf("repository_owner and repository must be set when scope = %q", actionScopeRepo)
		}
		if cfg.Org != "" {
			return cfg, fmt.Errorf("scope %q does not accept org", actionScopeRepo)
		}
	default:
		return cfg, fmt.Errorf("unsupported scope %q", scope)
	}

	return cfg, nil
}

func versionError(feature string, err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%s: %w", feature, err)
}

func requireVersion(client *gitea.Client, constraint, feature string) error {
	return versionError(feature, client.CheckServerVersionConstraint(constraint))
}

func readLocalFile(path string) ([]byte, error) {
	if path == "" {
		return nil, fmt.Errorf("path must be set")
	}

	return os.ReadFile(filepath.Clean(path))
}

func basenameOrValue(path, fallback string) string {
	if fallback != "" {
		return fallback
	}

	return filepath.Base(path)
}

// resolveOrganization returns the configured organization name, preferring the
// current `organization` attribute over the deprecated `organisation`.
func resolveOrganization(organization, organisation types.String) string {
	if org := organization.ValueString(); org != "" {
		return org
	}

	return organisation.ValueString()
}

func buildResourceID(parts ...string) string {
	return strings.Join(parts, ":")
}

func buildTwoPartID(left, right string) string {
	return fmt.Sprintf("%s:%s", left, right)
}

func parseTwoPartID(id, leftName, rightName string) (string, string, error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("unexpected ID format (%q). Expected %s:%s", id, leftName, rightName)
	}

	return parts[0], parts[1], nil
}

func buildThreePartID(a, b, c string) string {
	return fmt.Sprintf("%s:%s:%s", a, b, c)
}

func parseThreePartID(id, left, center, right string) (string, string, string, error) {
	parts := strings.SplitN(id, ":", 3)
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("unexpected ID format (%q). Expected %s:%s:%s", id, left, center, right)
	}

	return parts[0], parts[1], parts[2], nil
}

func buildFourPartID(a, b, c, d string) string {
	return fmt.Sprintf("%s:%s:%s:%s", a, b, c, d)
}

func parseFourPartID(id, aName, bName, cName, dName string) (string, string, string, string, error) {
	parts := strings.SplitN(id, ":", 4)
	if len(parts) != 4 {
		return "", "", "", "", fmt.Errorf("unexpected ID format (%q). Expected %s:%s:%s:%s", id, aName, bName, cName, dName)
	}

	return parts[0], parts[1], parts[2], parts[3], nil
}

func copyAndSortStrings(values []string) []string {
	out := append([]string(nil), values...)
	sort.Strings(out)

	return out
}

// normalizeSSHKey standardizes SSH key format for consistent comparison.
func normalizeSSHKey(key string) string {
	// Remove leading/trailing whitespace
	normalized := strings.TrimSpace(key)
	// Normalize line endings to Unix format
	normalized = strings.ReplaceAll(normalized, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	// Remove any trailing newlines
	normalized = strings.TrimRight(normalized, "\n")

	return normalized
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func derefInt64(value *int64) int {
	if value == nil {
		return 0
	}

	return int(*value)
}

func timePtrToString(value *time.Time) string {
	if value == nil {
		return ""
	}

	return value.Format(time.RFC3339)
}

func timeToString(value time.Time) string {
	if value.IsZero() {
		return ""
	}

	return value.Format(time.RFC3339)
}

const maxPaginatedPages = 100

func collectPaginated[T any](fetch func(page int) ([]T, error)) ([]T, error) {
	return collectPaginatedWithLimit(maxPaginatedPages, fetch)
}

func collectPaginatedWithLimit[T any](maxPages int, fetch func(page int) ([]T, error)) ([]T, error) {
	if maxPages < 1 {
		return nil, fmt.Errorf("maxPages must be at least 1")
	}

	all := make([]T, 0)

	for page := 1; page <= maxPages+1; page++ {
		items, err := fetch(page)
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			return all, nil
		}
		if page > maxPages {
			return nil, fmt.Errorf("pagination exceeded safety limit of %d pages", maxPages)
		}
		all = append(all, items...)
	}

	return all, nil
}
