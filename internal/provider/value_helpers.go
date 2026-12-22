package provider

import (
	"context"
	"fmt"
	"sort"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// configureDataSource extracts the gitea client from a data source configure
// request, reporting a diagnostic on type mismatch.
func configureDataSource(req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) *gitea.Client {
	if req.ProviderData == nil {
		return nil
	}

	client, ok := req.ProviderData.(*gitea.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *gitea.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return nil
	}

	return client
}

// repositoryIdentityDataSourceAttributes returns the shared repository owner
// and repository name attributes used by repository-scoped data sources.
func repositoryIdentityDataSourceAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		repositoryOwnerField: schema.StringAttribute{
			Required:    true,
			Description: "The repository owner.",
		},
		repositoryNameField: schema.StringAttribute{
			Required:    true,
			Description: "The repository name.",
		},
	}
}

// listToStringSlice converts a types.List of strings into a []string.
func listToStringSlice(ctx context.Context, list types.List) []string {
	if list.IsNull() || list.IsUnknown() {
		return []string{}
	}

	result := make([]string, 0, len(list.Elements()))

	for _, element := range list.Elements() {
		if v, ok := element.(types.String); ok && !v.IsNull() && !v.IsUnknown() {
			result = append(result, v.ValueString())
		}
	}

	return result
}

// setToStringSlice converts a types.Set of strings into a []string.
func setToStringSlice(ctx context.Context, set types.Set) []string {
	if set.IsNull() || set.IsUnknown() {
		return []string{}
	}

	result := make([]string, 0, len(set.Elements()))

	for _, element := range set.Elements() {
		if v, ok := element.(types.String); ok && !v.IsNull() && !v.IsUnknown() {
			result = append(result, v.ValueString())
		}
	}

	return result
}

// stringSliceToListValue converts a []string into a types.List.
func stringSliceToListValue(ctx context.Context, values []string) types.List {
	if len(values) == 0 {
		return types.ListValueMust(types.StringType, []attr.Value{})
	}

	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}

	return types.ListValueMust(types.StringType, elements)
}

// stringSliceToSetValue converts a []string into a types.Set.
func stringSliceToSetValue(ctx context.Context, values []string) types.Set {
	if len(values) == 0 {
		return types.SetValueMust(types.StringType, []attr.Value{})
	}

	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}

	return types.SetValueMust(types.StringType, elements)
}

// sortedStringSliceToListValue converts a []string into a sorted types.List.
func sortedStringSliceToListValue(ctx context.Context, values []string) types.List {
	sorted := append([]string(nil), values...)
	sort.Strings(sorted)

	return stringSliceToListValue(ctx, sorted)
}
