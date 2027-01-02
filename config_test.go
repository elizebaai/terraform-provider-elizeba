package main

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"testing"
)

func TestEndpoint(t *testing.T) {
	for _, endpoint := range []string{"http://example.invalid", "https://user@example.invalid", "https://example.invalid?query", "https://example.invalid"} {
		t.Setenv("ELIZEBA_ENDPOINT", endpoint)
		t.Setenv("ELIZEBA_TOKEN", "synthetic")
		var r provider.ConfigureResponse
		(&elizeba{}).Configure(t.Context(), provider.ConfigureRequest{}, &r)
		if r.Diagnostics.HasError() == (endpoint == "https://example.invalid") {
			t.Fatal(endpoint)
		}
	}
}

func TestMissingToken(t *testing.T) {
	if (Config{Endpoint: "https://example.invalid"}).valid() {
		t.Fatal("empty token accepted")
	}
}
