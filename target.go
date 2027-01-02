package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/elizebaai/elizeba-go/secrets"
	"github.com/elizebaai/elizeba-go/secrets/messages"
	"github.com/google/uuid"
)

type target struct {
	ID        string            `tfsdk:"id"`
	SecretID  string            `tfsdk:"secret_id"`
	Backend   string            `tfsdk:"backend"`
	Reference map[string]string `tfsdk:"reference"`
	Position  int64             `tfsdk:"position"`
	Plan      *provisioning     `tfsdk:"provisioning"`
}
type provisioning struct {
	Kind          string  `tfsdk:"kind"`
	Channel       *string `tfsdk:"channel"`
	Recipient     *string `tfsdk:"recipient"`
	Template      *string `tfsdk:"template"`
	EscalateTo    *string `tfsdk:"escalate_to"`
	ReminderHours *int64  `tfsdk:"reminder_hours"`
	MaxReminders  *int64  `tfsdk:"max_reminders"`
	EscalateHours *int64  `tfsdk:"escalate_hours"`
	TimeoutHours  *int64  `tfsdk:"timeout_hours"`
}

func value[T any](p *T) (zero T) {
	if p != nil {
		return *p
	}
	return zero
}
func optional[T comparable](val T, old *T) *T {
	var zero T
	if val == zero && old == nil {
		return nil
	}
	return &val
}
func (p *provisioning) wire() json.RawMessage {
	v := messages.Provisioning{Kind: p.Kind, Spec: messages.Instructions{
		Channel:       value(p.Channel),
		Recipient:     value(p.Recipient),
		Template:      value(p.Template),
		EscalateTo:    value(p.EscalateTo),
		ReminderHours: int(value(p.ReminderHours)),
		MaxReminders:  int(value(p.MaxReminders)),
		EscalateHours: int(value(p.EscalateHours)),
		TimeoutHours:  int(value(p.TimeoutHours)),
	}}
	b, _ := json.Marshal(v)
	return b
}
func (t *target) apply(ctx context.Context, c secrets.Client, action string) error {
	parent, err := uuid.Parse(t.SecretID)
	if err != nil {
		return errors.New("invalid secret ID")
	}
	if (action == "create" || action == "update") && (t.Position < 0 || t.Plan == nil || !validReference(t.Backend, t.Reference)) {
		return errors.New("invalid target configuration")
	}
	pos := int(t.Position)
	if action == "create" {
		list, err := c.ListTargets(ctx, parent)
		if err != nil {
			return err
		}
		ref, _ := json.Marshal(t.Reference)
		v, err := c.CreateTarget(ctx, parent, list.ETag, messages.TargetRequest{Position: &pos, Backend: t.Backend, Reference: ref, Provisioning: t.Plan.wire()})
		if err == nil {
			t.ID = v.Value.ID.String()
		}
		return err
	}
	id, err := uuid.Parse(t.ID)
	if err != nil {
		return errors.New("invalid target ID")
	}
	got, err := c.GetTarget(ctx, parent, id)
	if err != nil {
		return err
	}
	v := got.Value
	switch action {
	case "delete":
		_, err = c.DeleteTarget(ctx, parent, id, got.ETag)
	case "update":
		_, err = c.PatchTarget(ctx, parent, id, got.ETag, messages.TargetRequest{Position: &pos, Provisioning: t.Plan.wire()})
	case "read":
		if v.Provisioning == nil {
			return errors.New("target has no provisioning configuration")
		}
		t.Position, t.Backend, t.Reference = int64(v.Position), v.Backend, nil
		if json.Unmarshal(v.Reference, &t.Reference) != nil || !validReference(t.Backend, t.Reference) {
			return errors.New("unsupported reference")
		}
		p := t.Plan
		if p == nil {
			p = &provisioning{}
		}
		spec := v.Provisioning.Spec
		t.Plan = &provisioning{Kind: v.Provisioning.Kind,
			Channel:       optional(spec.Channel, p.Channel),
			Recipient:     optional(spec.Recipient, p.Recipient),
			Template:      optional(spec.Template, p.Template),
			EscalateTo:    optional(spec.EscalateTo, p.EscalateTo),
			ReminderHours: optional(int64(spec.ReminderHours), p.ReminderHours),
			MaxReminders:  optional(int64(spec.MaxReminders), p.MaxReminders),
			EscalateHours: optional(int64(spec.EscalateHours), p.EscalateHours),
			TimeoutHours:  optional(int64(spec.TimeoutHours), p.TimeoutHours),
		}
	}
	return err
}
