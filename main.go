package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/elizebaai/elizeba-go/connect"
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
	r.Schema = schema.Schema{Description: "Configure the API endpoint and either WorkOS Connect or an explicit token through the environment."}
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

func (*elizeba) Configure(_ context.Context, _ provider.ConfigureRequest, r *provider.ConfigureResponse) {
	cfg, err := environmentConfig()
	if err != nil {
		r.Diagnostics.AddError("Invalid Elizeba configuration", err.Error())
		return
	}
	transport := resty.New().SetBaseURL(cfg.Connect.Endpoint).SetTimeout(30 * time.Second).SetRedirectPolicy(resty.RedirectNoPolicy()).SetRetryCount(0).SetResponseBodyLimit(4 << 20)
	if cfg.Token != "" {
		r.ResourceData = &session{api: secrets.NewClientFromResty(transport, cfg.Token)}
		return
	}
	source, err := connect.New(cfg.Connect)
	if err != nil {
		r.Diagnostics.AddError("Invalid WorkOS Connect configuration", "Check the trusted HTTPS endpoint, issuer origin and application client ID.")
		return
	}
	r.ResourceData = &session{api: secrets.NewClientWithTokenSource(transport, source)}
}
