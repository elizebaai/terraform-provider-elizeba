package main

import (
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
)

func TestAuthentication(t *testing.T) {
	const endpoint = "https://api.example.invalid"
	const issuer = "https://auth.example.invalid"
	const id = "client_synthetic"
	const marker = "sensitive-fixture"
	for _, tc := range []struct {
		name, endpoint, issuer, id, secret, token string
		ok                                        bool
	}{
		{"explicit", endpoint, "", "", "", marker, true},
		{"browser", endpoint, issuer, id, "", "", true},
		{"machine", endpoint, issuer, id, marker, "", true},
		{"missing", endpoint, "", "", "", "", false},
		{"http", "http://example.invalid", "", "", "", marker, false},
		{"userinfo", "https://user@example.invalid", "", "", "", marker, false},
		{"query", endpoint + "?value=" + marker, "", "", "", marker, false},
		{"missing issuer", endpoint, "", id, marker, "", false},
		{"missing ID", endpoint, issuer, "", marker, "", false},
		{"invalid issuer", endpoint, "http://example.invalid", id, marker, "", false},
		{"invalid client", endpoint, issuer, "invalid", "", "", false},
		{"token and browser", endpoint, issuer, id, "", marker, false},
		{"token and machine", endpoint, issuer, id, marker, marker, false},
		{"token and secret", endpoint, "", "", marker, marker, false},
		{"token and issuer", endpoint, issuer, "", "", marker, false},
		{"token and ID", endpoint, "", id, "", marker, false},
		{"empty secret", endpoint, issuer, id, "", "", false},
		{"blank secret", endpoint, issuer, id, " ", "", false},
		{"empty token", endpoint, issuer, id, "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, ci := range []string{"true", "false"} {
				t.Setenv("CI", ci)
				for key, value := range map[string]string{"ELIZEBA_ENDPOINT": tc.endpoint, "ELIZEBA_ISSUER": tc.issuer, "ELIZEBA_CLIENT_ID": tc.id, "ELIZEBA_CLIENT_SECRET": tc.secret, "ELIZEBA_TOKEN": tc.token} {
					t.Setenv(key, value)
					if value == "" && !(key == "ELIZEBA_CLIENT_SECRET" && tc.name == "empty secret") && !(key == "ELIZEBA_TOKEN" && tc.name == "empty token") {
						if err := os.Unsetenv(key); err != nil {
							t.Fatal(err)
						}
					}
				}
				var r provider.ConfigureResponse
				(&elizeba{}).Configure(t.Context(), provider.ConfigureRequest{}, &r)
				for _, diag := range r.Diagnostics {
					if strings.Contains(diag.Summary()+diag.Detail(), marker) {
						t.Fatal("credential in diagnostic")
					}
				}
				if r.Diagnostics.HasError() == tc.ok || (r.ResourceData != nil) != tc.ok {
					t.Fatal("unexpected configuration result")
				}
			}
		})
	}
}
