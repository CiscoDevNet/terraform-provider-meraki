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

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"fmt"
	"os"
	"testing"

	goversion "github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccMerakiApplianceTrafficShapingUplinkSelection(t *testing.T) {
	if os.Getenv("TF_VAR_test_org") == "" || os.Getenv("TF_VAR_test_network") == "" || os.Getenv("TF_VAR_test_network_golden") == "" || os.Getenv("TF_VAR_test_appliance_1_serial") == "" {
		t.Skip("skipping test, set environment variable TF_VAR_test_org and TF_VAR_test_network and TF_VAR_test_network_golden and TF_VAR_test_appliance_1_serial")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("meraki_appliance_traffic_shaping_uplink_selection.test", "default_uplink", "wan1"))
	checks = append(checks, resource.TestCheckResourceAttr("meraki_appliance_traffic_shaping_uplink_selection.test", "load_balancing_enabled", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("meraki_appliance_traffic_shaping_uplink_selection.test", "failover_and_failback_immediate_enabled", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("meraki_appliance_traffic_shaping_uplink_selection.test", "wan_traffic_uplink_preferences.0.preferred_uplink", "wan1"))
	checks = append(checks, resource.TestCheckResourceAttr("meraki_appliance_traffic_shaping_uplink_selection.test", "wan_traffic_uplink_preferences.0.traffic_filters.0.type", "custom"))
	checks = append(checks, resource.TestCheckResourceAttr("meraki_appliance_traffic_shaping_uplink_selection.test", "wan_traffic_uplink_preferences.0.traffic_filters.0.protocol", "tcp"))
	checks = append(checks, resource.TestCheckResourceAttr("meraki_appliance_traffic_shaping_uplink_selection.test", "wan_traffic_uplink_preferences.0.traffic_filters.0.destination_cidr", "any"))
	checks = append(checks, resource.TestCheckResourceAttr("meraki_appliance_traffic_shaping_uplink_selection.test", "wan_traffic_uplink_preferences.0.traffic_filters.0.destination_port", "any"))
	checks = append(checks, resource.TestCheckResourceAttr("meraki_appliance_traffic_shaping_uplink_selection.test", "wan_traffic_uplink_preferences.0.traffic_filters.0.source_cidr", "any"))
	checks = append(checks, resource.TestCheckResourceAttr("meraki_appliance_traffic_shaping_uplink_selection.test", "wan_traffic_uplink_preferences.0.traffic_filters.0.source_port", "1-1024"))

	var steps []resource.TestStep
	var tfVersion *goversion.Version
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccMerakiApplianceTrafficShapingUplinkSelectionPrerequisitesConfig + testAccMerakiApplianceTrafficShapingUplinkSelectionConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccMerakiApplianceTrafficShapingUplinkSelectionPrerequisitesConfig + testAccMerakiApplianceTrafficShapingUplinkSelectionConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	importStateVerifyIgnore := []string{}
	steps = append(steps, resource.TestStep{
		ResourceName:            "meraki_appliance_traffic_shaping_uplink_selection.test",
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateIdFunc:       merakiApplianceTrafficShapingUplinkSelectionImportStateIdFunc("meraki_appliance_traffic_shaping_uplink_selection.test"),
		ImportStateVerifyIgnore: importStateVerifyIgnore,
		Check:                   resource.ComposeTestCheckFunc(checks...),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			terraformVersionCapture{Version: &tfVersion},
		},
		Steps: steps,
	})
}

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin importStateIdFunc

func merakiApplianceTrafficShapingUplinkSelectionImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		primary := s.RootModule().Resources[resourceName].Primary
		NetworkId := primary.Attributes["network_id"]

		return fmt.Sprintf("%s", NetworkId), nil
	}
}

// End of section. //template:end importStateIdFunc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites

const testAccMerakiApplianceTrafficShapingUplinkSelectionPrerequisitesConfig = `
variable "test_org" {}
variable "test_network" {}
variable "test_network_golden" {}
variable "test_appliance_1_serial" {}
data "meraki_organization" "test" {
  name = var.test_org
}
data "meraki_network" "test_golden_firmware" {
  organization_id = data.meraki_organization.test.id
  name            = var.test_network_golden
}
resource "meraki_network" "test" {
  organization_id      = data.meraki_organization.test.id
  name                 = var.test_network
  product_types        = ["switch", "wireless", "appliance"]
  copy_from_network_id = data.meraki_network.test_golden_firmware.id
}
resource "meraki_network_device_claim" "test" {
  network_id = meraki_network.test.id
  serials    = [var.test_appliance_1_serial]
}
resource "meraki_organization_early_access_features_opt_in" "test_vrf" {
  organization_id = data.meraki_organization.test.id
  short_name      = "has_mx_vrf_26_1_early_access"
}
resource "meraki_appliance_routing_vrfs_settings" "test" {
  organization_id = data.meraki_organization.test.id
  enabled         = true
  depends_on      = [
    meraki_network_device_claim.test,
  ]
}
resource "meraki_routing_vrf" "test" {
  organization_id   = data.meraki_organization.test.id
  name              = "test-vrf"
  appliance_enabled = true
  depends_on        = [
    meraki_organization_early_access_features_opt_in.test_vrf,
    meraki_appliance_routing_vrfs_settings.test,
  ]
}

`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccMerakiApplianceTrafficShapingUplinkSelectionConfig_minimum() string {
	config := `resource "meraki_appliance_traffic_shaping_uplink_selection" "test" {` + "\n"
	config += `  network_id = meraki_network_device_claim.test.network_id` + "\n"
	config += `  default_uplink = "wan2"` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll
func testAccMerakiApplianceTrafficShapingUplinkSelectionConfig_all() string {
	config := `resource "meraki_appliance_traffic_shaping_uplink_selection" "test" {` + "\n"
	config += `  network_id = meraki_network_device_claim.test.network_id` + "\n"
	config += `  default_uplink = "wan1"` + "\n"
	config += `  load_balancing_enabled = true` + "\n"
	config += `  failover_and_failback_immediate_enabled = true` + "\n"
	config += `  wan_traffic_uplink_preferences = [{` + "\n"
	config += `    preferred_uplink = "wan1"` + "\n"
	config += `    vrf_id = meraki_routing_vrf.test.id` + "\n"
	config += `    traffic_filters = [{` + "\n"
	config += `      type = "custom"` + "\n"
	config += `      protocol = "tcp"` + "\n"
	config += `      destination_cidr = "any"` + "\n"
	config += `      destination_port = "any"` + "\n"
	config += `      source_cidr = "any"` + "\n"
	config += `      source_port = "1-1024"` + "\n"
	config += `    }]` + "\n"
	config += `  }]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAdditional

// End of section. //template:end testAccConfigAdditional
