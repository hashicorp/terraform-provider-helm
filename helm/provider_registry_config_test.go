// Copyright IBM Corp. 2017, 2026
// SPDX-License-Identifier: MPL-2.0

package helm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The registry client must use the configured registry config file instead of
// the default one of Helm (#1709).
func TestProviderConfigure_registryConfigPath(t *testing.T) {
	const username, password = "user", "pass"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != username || p != password {
			w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	srvURL, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]struct {
		argument bool
		env      string
	}{
		"registry_config_path argument": {argument: true},
		"HELM_REGISTRY_CONFIG_PATH":     {env: "HELM_REGISTRY_CONFIG_PATH"},
		"HELM_REGISTRY_CONFIG":          {env: "HELM_REGISTRY_CONFIG"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			helmHome := t.TempDir()
			t.Setenv("HELM_CONFIG_HOME", helmHome)
			// Loading this file fails, so Configure only succeeds if it does
			// not touch the default registry config file.
			defaultPath := filepath.Join(helmHome, "registry", "config.json")
			if err := os.MkdirAll(filepath.Dir(defaultPath), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(defaultPath, []byte("not json"), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("DOCKER_CONFIG", t.TempDir())

			registryConfigPath := filepath.Join(t.TempDir(), "registry.json")
			config := map[string]tftypes.Value{}
			if tc.argument {
				config["registry_config_path"] = tftypes.NewValue(tftypes.String, registryConfigPath)
			}
			if tc.env != "" {
				t.Setenv(tc.env, registryConfigPath)
			}

			configureProviderWithRegistry(t, config, srv.URL, username, password)

			content, err := os.ReadFile(registryConfigPath)
			if err != nil {
				t.Fatalf("credentials were not stored in the configured registry config file: %s", err)
			}
			var stored struct {
				Auths map[string]json.RawMessage `json:"auths"`
			}
			if err := json.Unmarshal(content, &stored); err != nil {
				t.Fatal(err)
			}
			if _, ok := stored.Auths[srvURL.Host]; !ok {
				t.Errorf("no credentials for %s in the configured registry config file", srvURL.Host)
			}
		})
	}
}

// configureProviderWithRegistry runs Configure with the given provider
// arguments and one entry in `registries`. All other arguments are null.
func configureProviderWithRegistry(t *testing.T, config map[string]tftypes.Value, registryURL, username, password string) {
	t.Helper()
	ctx := context.Background()
	p := New("test")()

	var schemaResp provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema errors: %v", schemaResp.Diagnostics)
	}

	configType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	values := map[string]tftypes.Value{}
	for name, attrType := range configType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range config {
		values[name] = value
	}

	registriesType := configType.AttributeTypes["registries"].(tftypes.List)
	values["registries"] = tftypes.NewValue(registriesType, []tftypes.Value{
		tftypes.NewValue(registriesType.ElementType, map[string]tftypes.Value{
			"url":      tftypes.NewValue(tftypes.String, registryURL),
			"username": tftypes.NewValue(tftypes.String, username),
			"password": tftypes.NewValue(tftypes.String, password),
		}),
	})

	var resp provider.ConfigureResponse
	p.Configure(ctx, provider.ConfigureRequest{
		Config: tfsdk.Config{
			Raw:    tftypes.NewValue(configType, values),
			Schema: schemaResp.Schema,
		},
	}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected configure errors: %v", resp.Diagnostics)
	}
}
