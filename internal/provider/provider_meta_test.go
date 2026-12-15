// Copyright © 2023 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/netascode/go-meraki"
)

func providerMetaConfig(t *testing.T, moduleName *string) tfsdk.Config {
	t.Helper()
	ctx := context.Background()

	var resp provider.MetaSchemaResponse
	(&MerakiProvider{}).MetaSchema(ctx, provider.MetaSchemaRequest{}, &resp)
	objType := resp.Schema.Type().TerraformType(ctx)

	if moduleName == nil {
		// No provider_meta block declared by the module.
		return tfsdk.Config{Schema: resp.Schema, Raw: tftypes.NewValue(objType, nil)}
	}
	return tfsdk.Config{
		Schema: resp.Schema,
		Raw: tftypes.NewValue(objType, map[string]tftypes.Value{
			"module_name": tftypes.NewValue(tftypes.String, *moduleName),
		}),
	}
}

func strPtr(s string) *string { return &s }

func TestApplyProviderMeta(t *testing.T) {
	tests := []struct {
		name       string
		userAgent  string
		moduleName *string
		want       string
	}{
		{"no provider_meta block", "MerakiTerraform/1.0.0 Cisco", nil, "MerakiTerraform/1.0.0 Cisco"},
		{"empty module name", "MerakiTerraform/1.0.0 Cisco", strPtr(""), "MerakiTerraform/1.0.0 Cisco"},
		{"inserted before Cisco suffix", "MerakiTerraform/1.0.0 Cisco", strPtr("NAC/0.13.0"), "MerakiTerraform/1.0.0 NAC/0.13.0 Cisco"},
		{"appended without Cisco suffix", "custom-agent", strPtr("NAC/0.13.0"), "custom-agent NAC/0.13.0"},
		{"empty user agent", "", strPtr("NAC/0.13.0"), "NAC/0.13.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &meraki.Client{UserAgent: tt.userAgent}
			applyProviderMeta(client, context.Background(), providerMetaConfig(t, tt.moduleName))
			if client.UserAgent != tt.want {
				t.Errorf("UserAgent = %q, want %q", client.UserAgent, tt.want)
			}
		})
	}
}

func TestApplyProviderMetaOncePerClient(t *testing.T) {
	cfg := providerMetaConfig(t, strPtr("NAC/0.13.0"))

	first := &meraki.Client{UserAgent: "MerakiTerraform/1.0.0 Cisco"}
	for i := 0; i < 3; i++ {
		applyProviderMeta(first, context.Background(), cfg)
	}
	if want := "MerakiTerraform/1.0.0 NAC/0.13.0 Cisco"; first.UserAgent != want {
		t.Errorf("repeated calls: UserAgent = %q, want %q", first.UserAgent, want)
	}

	// A second client must still be updated, not skipped by process-wide state.
	second := &meraki.Client{UserAgent: "MerakiTerraform/1.0.0 Cisco"}
	applyProviderMeta(second, context.Background(), cfg)
	if want := "MerakiTerraform/1.0.0 NAC/0.13.0 Cisco"; second.UserAgent != want {
		t.Errorf("second client: UserAgent = %q, want %q", second.UserAgent, want)
	}
}

func TestApplyProviderMetaNilClient(t *testing.T) {
	// Must not panic, and must not block a real client from being updated.
	applyProviderMeta(nil, context.Background(), providerMetaConfig(t, strPtr("NAC/0.13.0")))

	client := &meraki.Client{UserAgent: "MerakiTerraform/1.0.0 Cisco"}
	applyProviderMeta(client, context.Background(), providerMetaConfig(t, strPtr("NAC/0.13.0")))
	if want := "MerakiTerraform/1.0.0 NAC/0.13.0 Cisco"; client.UserAgent != want {
		t.Errorf("UserAgent = %q, want %q", client.UserAgent, want)
	}
}
