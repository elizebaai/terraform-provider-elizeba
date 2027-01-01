package main

import (
	"context"
	"regexp"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var referenceName = regexp.MustCompile(`^[a-zA-Z0-9_.-]+(/[a-zA-Z0-9_.-]+)*$`)

func validReference(backend string, ref map[string]string) bool {
	switch backend {
	case "onepassword", "secret_manager", "kubernetes":
		return len(ref) == 1 && referenceName.MatchString(ref["path"])
	case "github":
		return len(ref) == 2 && referenceName.MatchString(ref["repository"]) && referenceName.MatchString(ref["name"])
	case "encrypted_postgres":
		id, err := uuid.Parse(ref["id"])
		return len(ref) == 1 && err == nil && id != uuid.Nil
	}
	return false
}

// Validate known inputs before planning. Values from other resources may still be unknown.
func (c *catalog[T]) ValidateConfig(ctx context.Context, q resource.ValidateConfigRequest, r *resource.ValidateConfigResponse) {
	if c.name != "secret_target" {
		return
	}
	var v struct {
		ID           types.String `tfsdk:"id"`
		Secret       types.String `tfsdk:"secret_id"`
		Backend      types.String `tfsdk:"backend"`
		Position     types.Int64  `tfsdk:"position"`
		Reference    types.Map    `tfsdk:"reference"`
		Provisioning types.Object `tfsdk:"provisioning"`
	}
	r.Diagnostics.Append(q.Config.Get(ctx, &v)...)
	if r.Diagnostics.HasError() {
		return
	}
	if v.Position.ValueInt64() < 0 {
		r.Diagnostics.AddError("Invalid position", "Use a zero-based target position.")
	}
	if v.Reference.IsUnknown() || v.Backend.IsUnknown() {
		return
	}
	ref := map[string]string{}
	for k, raw := range v.Reference.Elements() {
		if raw.IsUnknown() {
			return
		}
		ref[k] = raw.(types.String).ValueString()
	}
	if !validReference(v.Backend.ValueString(), ref) {
		r.Diagnostics.AddError("Invalid backend reference", "Supply only path, repository and name, or id as appropriate for the backend.")
	}
}
