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
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &OrganizationFirmwareUpgradesDataSource{}
	_ datasource.DataSourceWithConfigure = &OrganizationFirmwareUpgradesDataSource{}
)

func NewOrganizationFirmwareUpgradesDataSource() datasource.DataSource {
	return &OrganizationFirmwareUpgradesDataSource{}
}

type OrganizationFirmwareUpgradesDataSource struct {
	client *meraki.Client
}

func (d *OrganizationFirmwareUpgradesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_firmware_upgrades"
}

func (d *OrganizationFirmwareUpgradesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source can read the `Organization Firmware Upgrades` configuration in bulk.").String,

		Attributes: map[string]schema.Attribute{
			"organization_id": schema.StringAttribute{
				MarkdownDescription: "Organization ID",
				Required:            true,
			},
			"items": schema.SetNestedAttribute{
				MarkdownDescription: "The list of items",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The id of the object",
							Computed:            true,
						},
						"completed_at": schema.StringAttribute{
							MarkdownDescription: "Timestamp when upgrade completed. Null if status pending.",
							Computed:            true,
						},
						"product_types": schema.StringAttribute{
							MarkdownDescription: "product upgraded [wireless, appliance, switch, systemsManager, camera, cellularGateway, sensor]",
							Computed:            true,
						},
						"status": schema.StringAttribute{
							MarkdownDescription: "Status of upgrade event: [Cancelled, Completed]",
							Computed:            true,
						},
						"time": schema.StringAttribute{
							MarkdownDescription: "Scheduled start time",
							Computed:            true,
						},
						"upgrade_batch_id": schema.StringAttribute{
							MarkdownDescription: "The upgrade batch",
							Computed:            true,
						},
						"upgrade_id": schema.StringAttribute{
							MarkdownDescription: "The upgrade",
							Computed:            true,
						},
						"from_version_firmware": schema.StringAttribute{
							MarkdownDescription: "Firmware name",
							Computed:            true,
						},
						"from_version_id": schema.StringAttribute{
							MarkdownDescription: "Firmware version ID",
							Computed:            true,
						},
						"from_version_release_date": schema.StringAttribute{
							MarkdownDescription: "Release date of the firmware version",
							Computed:            true,
						},
						"from_version_release_type": schema.StringAttribute{
							MarkdownDescription: "Release type of the firmware version",
							Computed:            true,
						},
						"from_version_short_name": schema.StringAttribute{
							MarkdownDescription: "Firmware version short name",
							Computed:            true,
						},
						"network_id": schema.StringAttribute{
							MarkdownDescription: "ID of network",
							Computed:            true,
						},
						"network_name": schema.StringAttribute{
							MarkdownDescription: "The network",
							Computed:            true,
						},
						"to_version_firmware": schema.StringAttribute{
							MarkdownDescription: "Firmware name",
							Computed:            true,
						},
						"to_version_id": schema.StringAttribute{
							MarkdownDescription: "Firmware version ID",
							Computed:            true,
						},
						"to_version_release_date": schema.StringAttribute{
							MarkdownDescription: "Release date of the firmware version",
							Computed:            true,
						},
						"to_version_release_type": schema.StringAttribute{
							MarkdownDescription: "Release type of the firmware version",
							Computed:            true,
						},
						"to_version_short_name": schema.StringAttribute{
							MarkdownDescription: "Firmware version short name",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *OrganizationFirmwareUpgradesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*MerakiProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *OrganizationFirmwareUpgradesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	applyProviderMeta(d.client, ctx, req.ProviderMeta)
	var config DataSourceOrganizationFirmwareUpgrades

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", "OrganizationFirmwareUpgradesDataSource"))

	res, err := d.client.Get(config.getPath())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
		return
	}

	if res.Get("items").Exists() {
		res = meraki.Res{Result: res.Get("items")}
	}
	config.fromBody(ctx, res)

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", "OrganizationFirmwareUpgradesDataSource"))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read
