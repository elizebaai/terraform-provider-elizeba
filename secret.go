package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/elizebaai/elizeba-go/secrets"
	"github.com/elizebaai/elizeba-go/secrets/messages"
	"github.com/google/uuid"
)

type secret struct {
	ID          string  `tfsdk:"id"`
	Name        string  `tfsdk:"name"`
	Kind        string  `tfsdk:"kind"`
	Description *string `tfsdk:"description"`
	Policy      *policy `tfsdk:"rotation_policy"`
}
type policy struct {
	Schedule *string `tfsdk:"schedule" json:"schedule"`
	Timezone string  `tfsdk:"timezone" json:"timezone"`
	Status   string  `tfsdk:"status" json:"status"`
}

func (s *secret) apply(ctx context.Context, c secrets.Client, action string) error {
	in := messages.SecretRequest{Name: &s.Name, Description: s.Description, RotationPolicy: json.RawMessage("null")}
	if s.Policy != nil {
		in.RotationPolicy, _ = json.Marshal(struct {
			Kind string `json:"kind"`
			*policy
		}{"rotation", s.Policy})
	}
	if action == "create" {
		in.Kind = &s.Kind
		created, err := c.CreateSecret(ctx, in)
		if err == nil {
			s.ID = created.Value.ID.String()
		}
		return err
	}
	id, err := uuid.Parse(s.ID)
	if err != nil {
		return errors.New("invalid secret ID")
	}
	got, err := c.GetSecret(ctx, id)
	if err != nil {
		return err
	}
	v := got.Value
	switch action {
	case "delete":
		_, err = c.DeleteSecret(ctx, id, got.ETag)
	case "read":
		s.Name, s.Kind, s.Description, s.Policy = v.Name, v.Kind, v.Description, nil
		if p := v.RotationPolicy; p != nil {
			s.Policy = &policy{p.Schedule, p.Timezone, p.Status}
		}
	case "update":
		if s.Description == nil && v.Description != nil {
			return errors.New("the API cannot unset a description, use an empty string")
		}
		if p := v.RotationPolicy; p != nil && s.Policy != nil {
			var data map[string]any
			if json.Unmarshal(p.Spec, &data) != nil || len(data) > 0 {
				return errors.New("unsupported rotation specification")
			}
			p.Schedule, p.Timezone, p.Status = s.Policy.Schedule, s.Policy.Timezone, s.Policy.Status
			in.RotationPolicy, err = json.Marshal(p)
			if err != nil {
				return errors.New("invalid policy")
			}
		}
		_, err = c.PatchSecret(ctx, id, got.ETag, in)
	}
	return err
}
