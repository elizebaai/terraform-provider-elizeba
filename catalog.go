package main

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/elizebaai/elizeba-go/secrets"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type catalog[T secret | target] struct {
	name   string
	client *session
}

func (c *catalog[T]) Metadata(_ context.Context, q resource.MetadataRequest, r *resource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_" + c.name
}
func (c *catalog[T]) Configure(_ context.Context, q resource.ConfigureRequest, r *resource.ConfigureResponse) {
	if q.ProviderData == nil {
		return
	}
	var ok bool
	c.client, ok = q.ProviderData.(*session)
	if !ok {
		r.Diagnostics.AddError("Invalid provider configuration", "Expected an Elizeba client.")
	}
}
func (c *catalog[T]) Schema(_ context.Context, _ resource.SchemaRequest, r *resource.SchemaResponse) {
	a := map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}}
	fixed := schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	if c.name == "secret" {
		a["name"] = schema.StringAttribute{Required: true}
		a["kind"] = fixed
		a["description"] = schema.StringAttribute{Optional: true}
		a["rotation_policy"] = schema.SingleNestedAttribute{Optional: true, Attributes: map[string]schema.Attribute{
			"schedule": schema.StringAttribute{Optional: true}, "timezone": schema.StringAttribute{Required: true}, "status": schema.StringAttribute{Required: true},
		}}
	} else {
		a["secret_id"] = fixed
		a["backend"] = fixed
		a["reference"] = schema.MapAttribute{Required: true, ElementType: types.StringType, PlanModifiers: []planmodifier.Map{mapplanmodifier.RequiresReplace()}}
		a["position"] = schema.Int64Attribute{Required: true}
		attrs := map[string]schema.Attribute{"kind": schema.StringAttribute{Required: true}}
		for _, k := range []string{"channel", "recipient", "template", "escalate_to"} {
			attrs[k] = schema.StringAttribute{Optional: true}
		}
		for _, k := range []string{"reminder_hours", "max_reminders", "escalate_hours", "timeout_hours"} {
			attrs[k] = schema.Int64Attribute{Optional: true}
		}
		a["provisioning"] = schema.SingleNestedAttribute{Required: true, Attributes: attrs}
	}
	r.Schema = schema.Schema{Attributes: a}
}
func (c *catalog[T]) ImportState(ctx context.Context, q resource.ImportStateRequest, r *resource.ImportStateResponse) {
	id := q.ID
	if c.name == "secret_target" {
		parent, child, ok := strings.Cut(id, "/")
		if !ok || uuid.Validate(parent) != nil {
			r.Diagnostics.AddError("Invalid import ID", "Expected secret_uuid/target_uuid.")
			return
		}
		r.Diagnostics.Append(r.State.SetAttribute(ctx, path.Root("secret_id"), parent)...)
		id = child
	}
	if uuid.Validate(id) != nil {
		r.Diagnostics.AddError("Invalid import ID", "Expected a UUID.")
		return
	}
	r.Diagnostics.Append(r.State.SetAttribute(ctx, path.Root("id"), id)...)
}
func (c *catalog[T]) Create(ctx context.Context, q resource.CreateRequest, r *resource.CreateResponse) {
	var v T
	plan := q.Plan
	r.Diagnostics.Append(plan.SetAttribute(ctx, path.Root("id"), "")...)
	r.Diagnostics.Append(plan.Get(ctx, &v)...)
	c.run(ctx, "create", &v, &r.State, &r.Diagnostics)
}
func (c *catalog[T]) Read(ctx context.Context, q resource.ReadRequest, r *resource.ReadResponse) {
	var v T
	// Imported state only contains identifiers. Decode the rest after refresh.
	switch item := any(&v).(type) {
	case *secret:
		r.Diagnostics.Append(q.State.GetAttribute(ctx, path.Root("id"), &item.ID)...)
	case *target:
		r.Diagnostics.Append(q.State.GetAttribute(ctx, path.Root("id"), &item.ID)...)
		r.Diagnostics.Append(q.State.GetAttribute(ctx, path.Root("secret_id"), &item.SecretID)...)
		r.Diagnostics.Append(q.State.GetAttribute(ctx, path.Root("provisioning"), &item.Plan)...)
	}
	c.run(ctx, "read", &v, &r.State, &r.Diagnostics)
}
func (c *catalog[T]) Update(ctx context.Context, q resource.UpdateRequest, r *resource.UpdateResponse) {
	var v T
	r.Diagnostics.Append(q.Plan.Get(ctx, &v)...)
	c.run(ctx, "update", &v, &r.State, &r.Diagnostics)
}
func (c *catalog[T]) Delete(ctx context.Context, q resource.DeleteRequest, r *resource.DeleteResponse) {
	var v T
	r.Diagnostics.Append(q.State.Get(ctx, &v)...)
	c.run(ctx, "delete", &v, &r.State, &r.Diagnostics)
}

type operation interface {
	apply(context.Context, secrets.Client, string) error
}

func (c *catalog[T]) run(ctx context.Context, action string, v *T, state *tfsdk.State, d *diag.Diagnostics) {
	if d.HasError() {
		return
	}
	if c.client == nil {
		d.AddError("Missing provider configuration", "Configure the Elizeba provider.")
		return
	}
	c.client.Lock()
	defer c.client.Unlock()
	err := any(v).(operation).apply(ctx, c.client.api, action)
	if err != nil {
		var e *secrets.HTTPError
		if errors.As(err, &e) && e.Status == http.StatusNotFound && (action == "read" || action == "delete") {
			state.RemoveResource(ctx)
			return
		}
		d.AddError("Elizeba "+action+" failed", err.Error())
		return
	}
	if action != "delete" {
		d.Append(state.Set(ctx, v)...)
	}
}
