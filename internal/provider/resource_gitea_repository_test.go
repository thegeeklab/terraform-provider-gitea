package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestMigrateLegacyMigrationCloneAddresseValue(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		legacy   types.String
		current  types.String
		expected types.String
	}{
		"no legacy value keeps current": {
			legacy:   types.StringNull(),
			current:  types.StringValue("https://example.com/repo.git"),
			expected: types.StringValue("https://example.com/repo.git"),
		},
		"empty legacy value keeps current": {
			legacy:   types.StringValue(""),
			current:  types.StringValue("https://example.com/repo.git"),
			expected: types.StringValue("https://example.com/repo.git"),
		},
		"legacy value fills null current": {
			legacy:   types.StringValue("https://example.com/repo.git"),
			current:  types.StringNull(),
			expected: types.StringValue("https://example.com/repo.git"),
		},
		"legacy value fills empty current": {
			legacy:   types.StringValue("https://example.com/repo.git"),
			current:  types.StringValue(""),
			expected: types.StringValue("https://example.com/repo.git"),
		},
		"current value wins over legacy": {
			legacy:   types.StringValue("https://legacy.example.com/repo.git"),
			current:  types.StringValue("https://example.com/repo.git"),
			expected: types.StringValue("https://example.com/repo.git"),
		},
		"both null stays null": {
			legacy:   types.StringNull(),
			current:  types.StringNull(),
			expected: types.StringNull(),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual := migrateLegacyMigrationCloneAddresseValue(tc.legacy, tc.current)
			if !actual.Equal(tc.expected) {
				t.Fatalf("expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func TestRepositoryResourceUpgradeStateMigratesLegacyCloneAddresse(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	upgraders := (&GiteaRepositoryResource{}).UpgradeState(ctx)

	testCases := map[string]struct {
		version         int64
		rawState        map[string]interface{}
		expectedAddress string
	}{
		"version 1 copies legacy typo into empty address": {
			version: 1,
			rawState: map[string]interface{}{
				"migration_clone_addresse": "https://example.com/repo.git",
			},
			expectedAddress: "https://example.com/repo.git",
		},
		"version 1 keeps correct address over legacy typo": {
			version: 1,
			rawState: map[string]interface{}{
				"migration_clone_addresse": "https://legacy.example.com/repo.git",
				"migration_clone_address":  "https://example.com/repo.git",
			},
			expectedAddress: "https://example.com/repo.git",
		},
		"version 1 leaves address empty without legacy typo": {
			version: 1,
			rawState: map[string]interface{}{
				"migration_clone_address": "https://example.com/repo.git",
			},
			expectedAddress: "https://example.com/repo.git",
		},
		"version 0 copies legacy typo into empty address": {
			version: 0,
			rawState: map[string]interface{}{
				"migration_clone_addresse": "https://example.com/repo.git",
				"migration_clone_address":  "",
			},
			expectedAddress: "https://example.com/repo.git",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			upgrader, ok := upgraders[tc.version]
			if !ok {
				t.Fatalf("no state upgrader registered for version %d", tc.version)
			}

			if upgrader.PriorSchema == nil {
				t.Fatalf("state upgrader for version %d has no prior schema", tc.version)
			}

			rawJSON, err := json.Marshal(tc.rawState)
			if err != nil {
				t.Fatalf("marshalling raw state: %v", err)
			}

			priorStateValue, err := (&tfprotov6.RawState{JSON: rawJSON}).UnmarshalWithOpts(
				upgrader.PriorSchema.Type().TerraformType(ctx),
				tfprotov6.UnmarshalOpts{
					ValueFromJSONOpts: tftypes.ValueFromJSONOpts{
						IgnoreUndefinedAttributes: true,
					},
				},
			)
			if err != nil {
				t.Fatalf("unmarshalling prior state: %v", err)
			}

			req := resource.UpgradeStateRequest{
				State: &tfsdk.State{
					Raw:    priorStateValue,
					Schema: *upgrader.PriorSchema,
				},
			}
			resp := resource.UpgradeStateResponse{
				State: tfsdk.State{
					Schema: repositoryResourceSchema(),
				},
			}

			upgrader.StateUpgrader(ctx, req, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("state upgrade returned diagnostics: %v", resp.Diagnostics)
			}

			var data GiteaRepositoryResourceModel
			if diags := resp.State.Get(ctx, &data); diags.HasError() {
				t.Fatalf("reading upgraded state: %v", diags)
			}

			if actual := data.MigrationCloneAddress.ValueString(); actual != tc.expectedAddress {
				t.Fatalf("expected migration_clone_address %q, got %q", tc.expectedAddress, actual)
			}
		})
	}
}
