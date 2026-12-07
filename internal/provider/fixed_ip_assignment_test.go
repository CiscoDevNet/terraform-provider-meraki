// Copyright © 2024 Cisco Systems, Inc. and its affiliates.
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

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/netascode/go-meraki"
	"github.com/tidwall/gjson"
)

func TestFixedIPAssignmentConfig(t *testing.T) {
	ctx := context.Background()
	server := providerserver.NewProtocol6(New("test")())()
	schemas, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, resourceName := range []string{"meraki_appliance_vlan", "meraki_appliance_vlan_dhcp", "meraki_appliance_vlans"} {
		for _, tc := range []struct {
			name       string
			ip         any
			clientName any
			wantError  bool
		}{
			{"unnamed", "10.0.0.20", nil, false},
			{"named", "10.0.0.20", "client", false},
			{"missing_ip", nil, "client", true},
		} {
			t.Run(resourceName+"/"+tc.name, func(t *testing.T) {
				schema := schemas.ResourceSchemas[resourceName]
				typ := schema.ValueType().(tftypes.Object)
				values := map[string]tftypes.Value{}
				for key, attrType := range typ.AttributeTypes {
					values[key] = tftypes.NewValue(attrType, nil)
				}
				for key, value := range map[string]string{"organization_id": "test-org", "network_id": "L_test", "vlan_id": "10", "name": "Test VLAN"} {
					if attrType, ok := typ.AttributeTypes[key]; ok {
						values[key] = tftypes.NewValue(attrType, value)
					}
				}
				assignmentType, assignmentValues := typ, values
				if resourceName == "meraki_appliance_vlans" {
					assignmentType = typ.AttributeTypes["items"].(tftypes.Set).ElementType.(tftypes.Object)
					assignmentValues = map[string]tftypes.Value{}
					for key, attrType := range assignmentType.AttributeTypes {
						assignmentValues[key] = tftypes.NewValue(attrType, nil)
					}
					assignmentValues["vlan_id"] = tftypes.NewValue(tftypes.String, "10")
					assignmentValues["name"] = tftypes.NewValue(tftypes.String, "Test VLAN")
				}
				mapType := assignmentType.AttributeTypes["fixed_ip_assignments"].(tftypes.Map)
				itemType := mapType.ElementType.(tftypes.Object)
				item := tftypes.NewValue(itemType, map[string]tftypes.Value{
					"ip":   tftypes.NewValue(tftypes.String, tc.ip),
					"name": tftypes.NewValue(tftypes.String, tc.clientName),
				})
				assignmentValues["fixed_ip_assignments"] = tftypes.NewValue(mapType, map[string]tftypes.Value{"00:11:22:33:44:55": item})
				if resourceName == "meraki_appliance_vlans" {
					values["items"] = tftypes.NewValue(typ.AttributeTypes["items"], []tftypes.Value{tftypes.NewValue(assignmentType, assignmentValues)})
				}
				config, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, values))
				if err != nil {
					t.Fatal(err)
				}
				resp, err := server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{TypeName: resourceName, Config: &config})
				if err != nil {
					t.Fatal(err)
				}
				hasError := false
				for _, diag := range resp.Diagnostics {
					if diag.Severity == tfprotov6.DiagnosticSeverityError {
						hasError = true
						if !tc.wantError {
							t.Errorf("%s: %s", diag.Summary, diag.Detail)
						}
					}
				}
				if hasError != tc.wantError {
					t.Errorf("validation error = %v, want %v", hasError, tc.wantError)
				}
			})
		}
	}
}

func TestFixedIPAssignmentRoundTrip(t *testing.T) {
	ctx := context.Background()
	raw := `{"fixedIpAssignments":{"00:11:22:33:44:55":{"ip":"10.0.0.20"},"00:11:22:33:44:66":{"ip":"10.0.0.11","name":"client2"}}}`
	res := meraki.Res{Result: gjson.Parse(raw)}
	vlan := ApplianceVLAN{}
	vlan.fromBody(ctx, res)
	dhcp := ApplianceVLANDHCP{}
	dhcp.fromBody(ctx, res)
	for name, body := range map[string]string{
		"vlan": vlan.toBody(ctx, ApplianceVLAN{}),
		"dhcp": dhcp.toBody(ctx, ApplianceVLANDHCP{}),
	} {
		t.Run(name, func(t *testing.T) {
			assignments := gjson.Get(body, "fixedIpAssignments")
			unnamed := assignments.Get("00:11:22:33:44:55")
			named := assignments.Get("00:11:22:33:44:66")
			if unnamed.Get("ip").String() != "10.0.0.20" || unnamed.Get("name").Exists() {
				t.Fatalf("unnamed assignment changed: %s", unnamed.Raw)
			}
			if named.Get("ip").String() != "10.0.0.11" || named.Get("name").String() != "client2" {
				t.Fatalf("named assignment changed: %s", named.Raw)
			}
		})
	}
}
