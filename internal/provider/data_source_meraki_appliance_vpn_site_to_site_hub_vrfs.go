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
	"context"
	"fmt"

	"github.com/CiscoDevNet/terraform-provider-meraki/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-meraki"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &ApplianceVPNSiteToSiteHubVRFsDataSource{}
	_ datasource.DataSourceWithConfigure = &ApplianceVPNSiteToSiteHubVRFsDataSource{}
)

func NewApplianceVPNSiteToSiteHubVRFsDataSource() datasource.DataSource {
	return &ApplianceVPNSiteToSiteHubVRFsDataSource{}
}

type ApplianceVPNSiteToSiteHubVRFsDataSource struct {
	client *meraki.Client
}

func (d *ApplianceVPNSiteToSiteHubVRFsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_appliance_vpn_site_to_site_hub_vrfs"
}

func (d *ApplianceVPNSiteToSiteHubVRFsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source can read the `Appliance VPN Site to Site Hub VRFs` configuration.").AddEarlyAccessDescription().String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object",
				Computed:            true,
			},
			"network_id": schema.StringAttribute{
				MarkdownDescription: "Network ID",
				Required:            true,
			},
			"hub_network_id": schema.StringAttribute{
				MarkdownDescription: "Hub network ID",
				Required:            true,
			},
			"vrfs": schema.ListNestedAttribute{
				MarkdownDescription: "The list of VRFs for this source and hub mapping.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The VRF ID. Use `0` for the default VRF.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *ApplianceVPNSiteToSiteHubVRFsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*MerakiProviderData).Client
}

// End of section. //template:end model

// Read fetches the resource's current configuration.
// Custom (not-generated) changes: use ApplianceSiteToSiteVPN endpoint instead,
// as that uses the proper L_* IDs for combined networks
// instead of the N_* IDs used by the organization-level hubs VRFs endpoint
// that cannot be inferred from the L_* network IDs.
func (d *ApplianceVPNSiteToSiteHubVRFsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	applyProviderMeta(d.client, ctx, req.ProviderMeta)
	var config DataSourceApplianceVPNSiteToSiteHubVRFs

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", config.Id.String()))

	vpnConfig := ApplianceSiteToSiteVPN{
		NetworkId: config.NetworkId,
	}
	res, err := d.client.Get(vpnConfig.getPath())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve appliance site-to-site VPN (GET), got error: %s, %s", err, res.String()))
		return
	}

	found := false
	if value := res.Get("hubs"); value.Exists() && value.Value() != nil {
		value.ForEach(func(k, v gjson.Result) bool {
			if config.HubNetworkId.ValueString() == v.Get("hubId").String() {
				res = meraki.Res{Result: v}
				found = true
				return false
			}
			return true
		})
	}
	if !found {
		resp.Diagnostics.AddError("Data Error", fmt.Sprintf("Failed to find hub %s in appliance site-to-site VPN GET response", config.HubNetworkId.String()))
		return
	}

	config.fromBody(ctx, res)
	config.Id = config.HubNetworkId

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", config.Id.ValueString()))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}
