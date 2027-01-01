package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/elizebaai/elizeba-go/secrets"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"resty.dev/v3"
)

func lifecycle[T secret | target](t *testing.T, c *catalog[T], v T) {
	t.Helper()
	ctx := context.Background()
	schema := resource.SchemaResponse{}
	c.Schema(ctx, resource.SchemaRequest{}, &schema)
	plan := tfsdk.Plan{Schema: schema.Schema}
	if d := plan.Set(ctx, &v); d.HasError() {
		t.Fatal(d)
	}
	state := tfsdk.State{Schema: schema.Schema}
	create := resource.CreateResponse{State: state}
	c.Create(ctx, resource.CreateRequest{Plan: plan}, &create)
	if create.Diagnostics.HasError() {
		t.Fatal(create.Diagnostics)
	}
	read := resource.ReadResponse{State: create.State}
	c.Read(ctx, resource.ReadRequest{State: create.State}, &read)
	if read.Diagnostics.HasError() {
		t.Fatal(read.Diagnostics)
	}
	if !read.State.Raw.Equal(create.State.Raw) {
		t.Fatal("unexpected post-create drift")
	}
	key := "00000000-0000-4000-8000-000000000001"
	if c.name == "secret_target" {
		key += "/00000000-0000-4000-8000-000000000002"
	}
	imported := resource.ImportStateResponse{State: tfsdk.State{Schema: schema.Schema, Raw: tftypes.NewValue(schema.Schema.Type().TerraformType(ctx), nil)}}
	c.ImportState(ctx, resource.ImportStateRequest{ID: key}, &imported)
	if imported.Diagnostics.HasError() {
		t.Fatal(imported.Diagnostics)
	}
	refreshed := resource.ReadResponse{State: imported.State}
	c.Read(ctx, resource.ReadRequest{State: imported.State}, &refreshed)
	if refreshed.Diagnostics.HasError() {
		t.Fatal(refreshed.Diagnostics)
	}
	if !refreshed.State.Raw.Equal(read.State.Raw) {
		t.Fatal("import did not reconstruct state")
	}
	update := resource.UpdateResponse{State: read.State}
	c.Update(ctx, resource.UpdateRequest{Plan: tfsdk.Plan{Schema: schema.Schema, Raw: read.State.Raw}, State: read.State}, &update)
	if update.Diagnostics.HasError() {
		t.Fatal(update.Diagnostics)
	}
	del := resource.DeleteResponse{State: update.State}
	c.Delete(ctx, resource.DeleteRequest{State: update.State}, &del)
	if del.Diagnostics.HasError() {
		t.Fatal(del.Diagnostics)
	}
}

func TestCatalog(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000001"
	const child = "00000000-0000-4000-8000-000000000002"
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("ETag", `"1"`)
		if r.Method != "GET" && r.URL.Path != "/secrets" && r.Header.Get("If-Match") != `"1"` {
			w.WriteHeader(412)
			return
		}
		if r.Method == "DELETE" {
			w.WriteHeader(204)
			return
		}
		if r.Method == "POST" {
			w.WriteHeader(201)
		}
		switch r.URL.Path {
		case "/secrets", "/secrets/" + id:
			if r.Method == "POST" {
				var body struct {
					Policy struct {
						Status string `json:"status"`
					} `json:"rotation_policy"`
				}
				if json.NewDecoder(r.Body).Decode(&body) != nil || body.Policy.Status != "active" {
					t.Error("missing embedded policy")
				}
			}
			_, _ = w.Write([]byte(`{"id":"` + id + `","name":"example","kind":"api_key","rotation_policy":{"kind":"rotation","timezone":"UTC","spec":{},"status":"active"}}`))
		case "/secrets/" + id + "/targets", "/secrets/" + id + "/targets/" + child:
			if r.Method == "GET" && r.URL.Path == "/secrets/"+id+"/targets" {
				_, _ = w.Write([]byte("[]"))
				return
			}
			_, _ = w.Write([]byte(`{"id":"` + child + `","position":1,"backend":"secret_manager","reference":{"path":"gsm/test"},"provisioning":{"kind":"import-primary","spec":{}}}`))
		default:
			t.Error("unexpected path")
		}
	}))
	defer srv.Close()
	transport := resty.NewWithClient(srv.Client()).SetBaseURL(srv.URL)
	defer func() { _ = transport.Close() }()
	s := &session{api: secrets.NewClientFromResty(transport, "synthetic")}
	lifecycle(t, &catalog[secret]{name: "secret", client: s}, secret{Name: "example", Kind: "api_key", Policy: &policy{Timezone: "UTC", Status: "active"}})
	lifecycle(t, &catalog[target]{name: "secret_target", client: s}, target{SecretID: id, Backend: "secret_manager", Reference: map[string]string{"path": "gsm/test"}, Position: 1, Plan: &provisioning{Kind: "import-primary"}})
}

func TestRefreshConflictAndRemoval(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000001"
	var missing atomic.Bool
	var writes atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if missing.Load() {
			http.NotFound(w, r)
			return
		}
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("ETag", `"9"`)
			_, _ = w.Write([]byte(`{"id":"` + id + `","name":"drift","kind":"api_key"}`))
			return
		}
		writes.Add(1)
		if r.Method != "PATCH" || r.Header.Get("If-Match") != `"9"` {
			t.Error("wrong mutation")
		}
		http.Error(w, "synthetic-private-detail", 412)
	}))
	defer srv.Close()
	transport := resty.NewWithClient(srv.Client()).SetBaseURL(srv.URL)
	defer func() { _ = transport.Close() }()
	c := &catalog[secret]{name: "secret", client: &session{api: secrets.NewClientFromResty(transport, "synthetic")}}
	ctx := t.Context()
	var sc resource.SchemaResponse
	c.Schema(ctx, resource.SchemaRequest{}, &sc)
	state := tfsdk.State{Schema: sc.Schema}
	if d := state.Set(ctx, secret{ID: id, Name: "original", Kind: "api_key"}); d.HasError() {
		t.Fatal(d)
	}
	r := resource.ReadResponse{State: state}
	c.Read(ctx, resource.ReadRequest{State: state}, &r)
	var got secret
	if r.Diagnostics.HasError() || r.State.Get(ctx, &got).HasError() || got.Name != "drift" {
		t.Fatal("missed drift")
	}
	u := resource.UpdateResponse{State: r.State}
	c.Update(ctx, resource.UpdateRequest{State: r.State, Plan: tfsdk.Plan{Schema: sc.Schema, Raw: state.Raw}}, &u)
	if !u.Diagnostics.HasError() || u.Diagnostics[0].Detail() != "catalog request failed (HTTP 412)" || writes.Load() != 1 || !u.State.Raw.Equal(r.State.Raw) {
		t.Fatal(u.Diagnostics)
	}
	missing.Store(true)
	c.Read(ctx, resource.ReadRequest{State: state}, &r)
	if r.Diagnostics.HasError() || !r.State.Raw.IsNull() {
		t.Fatal("stale state")
	}
}
func TestTargetReference(t *testing.T) {
	for _, ref := range []map[string]string{{"value": "synthetic"}, {"path": "x", "token": "synthetic"}, {"path": "https://example.invalid"}} {
		if validReference("onepassword", ref) {
			t.Fatal("accepted invalid reference")
		}
	}
	if !validReference("github", map[string]string{"repository": "example/repo", "name": "EXAMPLE"}) {
		t.Fatal("rejected repository reference")
	}
}
