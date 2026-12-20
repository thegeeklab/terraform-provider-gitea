package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// sshKeyNormalizeModifier suppresses diffs caused only by SSH key formatting
// differences (whitespace and line ending normalization).
type sshKeyNormalizeModifier struct{}

func (m sshKeyNormalizeModifier) Description(_ context.Context) string {
	return "Suppresses diffs caused only by SSH key line-ending and whitespace differences."
}

func (m sshKeyNormalizeModifier) MarkdownDescription(_ context.Context) string {
	return "Suppresses diffs caused only by SSH key line-ending and whitespace differences."
}

func (m sshKeyNormalizeModifier) PlanModifyString(
	_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse,
) {
	if req.PlanValue.IsUnknown() || req.PlanValue.IsNull() ||
		req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}

	if normalizeSSHKey(req.PlanValue.ValueString()) == normalizeSSHKey(req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}

// sshKeyPlanModifiers returns the plan modifiers used for armored SSH key
// attributes: normalize the diff and replace only when the key truly changes.
func sshKeyPlanModifiers() []planmodifier.String {
	return []planmodifier.String{
		sshKeyNormalizeModifier{},
		stringplanmodifier.RequiresReplaceIf(
			func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
				resp.RequiresReplace = normalizeSSHKey(req.PlanValue.ValueString()) != normalizeSSHKey(req.StateValue.ValueString())
			},
			"If the value of this attribute changes, Terraform will destroy and recreate the resource.",
			"If the value of this attribute changes, Terraform will destroy and recreate the resource.",
		),
	}
}
