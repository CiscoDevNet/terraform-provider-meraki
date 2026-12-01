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

func TestAccMerakiApplianceVPNSiteToSiteHubVRFs(t *testing.T) {
	if os.Getenv("TF_VAR_test_org") == "" || os.Getenv("TF_VAR_test_network") == "" || os.Getenv("TF_VAR_test_network_2") == "" || os.Getenv("TF_VAR_test_network_golden") == "" || os.Getenv("TF_VAR_test_appliance_1_serial") == "" || os.Getenv("TF_VAR_test_appliance_2_serial") == "" {
		t.Skip("skipping test, set environment variable TF_VAR_test_org and TF_VAR_test_network and TF_VAR_test_network_2 and TF_VAR_test_network_golden and TF_VAR_test_appliance_1_serial and TF_VAR_test_appliance_2_serial")
	}
	var checks []resource.TestCheckFunc

	var steps []resource.TestStep
	var tfVersion *goversion.Version
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccMerakiApplianceVPNSiteToSiteHubVRFsPrerequisitesConfig + testAccMerakiApplianceVPNSiteToSiteHubVRFsConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccMerakiApplianceVPNSiteToSiteHubVRFsPrerequisitesConfig + testAccMerakiApplianceVPNSiteToSiteHubVRFsConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	importStateVerifyIgnore := []string{}
	steps = append(steps, resource.TestStep{
		ResourceName:            "meraki_appliance_vpn_site_to_site_hub_vrfs.test",
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateIdFunc:       merakiApplianceVPNSiteToSiteHubVRFsImportStateIdFunc("meraki_appliance_vpn_site_to_site_hub_vrfs.test"),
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

func merakiApplianceVPNSiteToSiteHubVRFsImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		primary := s.RootModule().Resources[resourceName].Primary
		NetworkId := primary.Attributes["network_id"]
		HubNetworkId := primary.Attributes["hub_network_id"]

		return fmt.Sprintf("%s,%s", NetworkId, HubNetworkId), nil
	}
}

// End of section. //template:end importStateIdFunc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites

const testAccMerakiApplianceVPNSiteToSiteHubVRFsPrerequisitesConfig = `
variable "test_org" {}
variable "test_network" {}
variable "test_network_2" {}
variable "test_network_golden" {}
variable "test_appliance_1_serial" {}
variable "test_appliance_2_serial" {}
data "meraki_organization" "test" {
  name = var.test_org
}
resource "meraki_organization_early_access_features_opt_in" "test_vrf" {
  organization_id = data.meraki_organization.test.id
  short_name      = "has_mx_vrf_26_1_early_access"
}
data "meraki_network" "test_golden_firmware" {
  organization_id = data.meraki_organization.test.id
  name            = var.test_network_golden
}
resource "meraki_network" "test" {
  organization_id      = data.meraki_organization.test.id
  name                 = var.test_network
  product_types        = ["switch", "wireless", "appliance", "sensor", "camera"]
  copy_from_network_id = data.meraki_network.test_golden_firmware.id
}
resource "meraki_network_device_claim" "test" {
  network_id = meraki_network.test.id
  serials    = [var.test_appliance_1_serial]
}
resource "meraki_network" "test_spoke" {
  organization_id      = data.meraki_organization.test.id
  name                 = var.test_network_2
  product_types        = ["switch", "wireless", "appliance", "sensor", "camera"]
  copy_from_network_id = data.meraki_network.test_golden_firmware.id
}
resource "meraki_network_device_claim" "test_spoke" {
  network_id = meraki_network.test.id
  serials    = [var.test_appliance_2_serial]
}
resource "meraki_appliance_routing_vrfs_settings" "test" {
  organization_id = data.meraki_organization.test.id
  enabled         = true
}
resource "meraki_appliance_site_to_site_vpn" "test" {
  network_id = meraki_network.test.id
  mode       = "hub"
  depends_on = [
    meraki_appliance_vlan.test,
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
resource "meraki_appliance_vlans_settings" "test" {
  network_id = meraki_network.test.id
  vlans_enabled = true
}
resource "meraki_appliance_vlan" "test" {
  network_id   = meraki_network.test.id
  name         = "test vlan 10"
  vlan_id      = 10
  appliance_ip = "192.168.128.1"
  subnet       = "192.168.128.0/24"
  vrf_id       = meraki_routing_vrf.test.id
  depends_on   = [
    meraki_network_device_claim.test,
    meraki_appliance_vlans_settings.test,
  ]
}
resource "meraki_appliance_vlans_settings" "test_spoke" {
  network_id = meraki_network.test_spoke.id
  vlans_enabled = true
}
resource "meraki_appliance_vlan" "test_spoke" {
  network_id   = meraki_network.test_spoke.id
  name         = "test vlan 20"
  vlan_id      = 20
  appliance_ip = "192.168.129.1"
  subnet       = "192.168.129.0/24"
  vrf_id       = meraki_routing_vrf.test.id
  depends_on   = [
    meraki_network_device_claim.test_spoke,
    meraki_appliance_vlans_settings.test_spoke,
  ]
}
resource "meraki_appliance_site_to_site_vpn" "test_spoke" {
  network_id = meraki_network.test_spoke.id
  mode       = "spoke"
  hubs       = [
    {
      hub_id            = meraki_network.test.id
      use_default_route = true
    }
  ]
  depends_on = [
    meraki_appliance_site_to_site_vpn.test,
    meraki_appliance_vlan.test_spoke,
  ]
}

`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccMerakiApplianceVPNSiteToSiteHubVRFsConfig_minimum() string {
	config := `resource "meraki_appliance_vpn_site_to_site_hub_vrfs" "test" {` + "\n"
	config += `  network_id = meraki_appliance_site_to_site_vpn.test_spoke.network_id` + "\n"
	config += `  hub_network_id = meraki_network.test.id` + "\n"
	config += `  vrfs = [{` + "\n"
	config += `    id = meraki_routing_vrf.test.id` + "\n"
	config += `  }]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll
func testAccMerakiApplianceVPNSiteToSiteHubVRFsConfig_all() string {
	config := `resource "meraki_appliance_vpn_site_to_site_hub_vrfs" "test" {` + "\n"
	config += `  network_id = meraki_appliance_site_to_site_vpn.test_spoke.network_id` + "\n"
	config += `  hub_network_id = meraki_network.test.id` + "\n"
	config += `  vrfs = [{` + "\n"
	config += `    id = meraki_routing_vrf.test.id` + "\n"
	config += `  }]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAdditional

// End of section. //template:end testAccConfigAdditional
