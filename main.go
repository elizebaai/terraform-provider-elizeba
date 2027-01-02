package main

import (
	"context"
	"log"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/elizebaai/elizeba-go/secrets"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"resty.dev/v3"
)

var version = "dev"

func main() {
	err := providerserver.Serve(context.Background(), func() provider.Provider { return &elizeba{} }, providerserver.ServeOpts{Address: "registry.terraform.io/elizebaai/elizeba"})
	if err != nil {
		log.Fatal(err)
	}
}

type elizeba struct{}

func (*elizeba) Metadata(_ context.Context, _ provider.MetadataRequest, r *provider.MetadataResponse) {
	r.TypeName = "elizeba"
	r.Version = version
}
func (*elizeba) Schema(_ context.Context, _ provider.SchemaRequest, r *provider.SchemaResponse) {
	r.Schema = schema.Schema{Description: "Configure ELIZEBA_ENDPOINT and ELIZEBA_TOKEN in the environment."}
}
func (*elizeba) DataSources(context.Context) []func() datasource.DataSource { return nil }
func (*elizeba) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		func() resource.Resource { return &catalog[secret]{name: "secret"} },
		func() resource.Resource { return &catalog[target]{name: "secret_target"} },
	}
}

type session struct {
	sync.Mutex
	api secrets.Client
}

type Config struct {
	Endpoint string
	Token    string
}

func (cfg Config) valid() bool {
	u, err := url.Parse(cfg.Endpoint)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && cfg.Token != ""
}

func (*elizeba) Configure(_ context.Context, _ provider.ConfigureRequest, r *provider.ConfigureResponse) {
	cfg := Config{Endpoint: os.Getenv("ELIZEBA_ENDPOINT"), Token: os.Getenv("ELIZEBA_TOKEN")}
	if !cfg.valid() {
		r.Diagnostics.AddError("Missing or invalid credentials", "Set ELIZEBA_ENDPOINT to an HTTPS base URL and ELIZEBA_TOKEN to an access token.")
		return
	}
	transport := resty.New().SetBaseURL(cfg.Endpoint).SetTimeout(30 * time.Second).SetRedirectPolicy(resty.RedirectNoPolicy()).SetRetryCount(0).SetResponseBodyLimit(4 << 20)
	r.ResourceData = &session{api: secrets.NewClientFromResty(transport, cfg.Token)}
}
