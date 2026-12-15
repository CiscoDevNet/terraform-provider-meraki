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
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-meraki"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &SwitchRoutingMulticastDataSource{}
	_ datasource.DataSourceWithConfigure = &SwitchRoutingMulticastDataSource{}
)

func NewSwitchRoutingMulticastDataSource() datasource.DataSource {
	return &SwitchRoutingMulticastDataSource{}
}

type SwitchRoutingMulticastDataSource struct {
	client *meraki.Client
}

func (d *SwitchRoutingMulticastDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_switch_routing_multicast"
}

func (d *SwitchRoutingMulticastDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source can read the `Switch Routing Multicast` configuration.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object",
				Computed:            true,
			},
			"network_id": schema.StringAttribute{
				MarkdownDescription: "Network ID",
				Required:            true,
			},
			"default_settings_flood_unknown_multicast_traffic_enabled": schema.BoolAttribute{
				MarkdownDescription: "Flood unknown multicast traffic setting for entire network",
				Computed:            true,
			},
			"default_settings_igmp_snooping_enabled": schema.BoolAttribute{
				MarkdownDescription: "IGMP snooping setting for entire network",
				Computed:            true,
			},
			"overrides": schema.ListNestedAttribute{
				MarkdownDescription: "Array of paired switches/stacks/profiles and corresponding multicast settings. An empty array will clear the multicast settings.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"flood_unknown_multicast_traffic_enabled": schema.BoolAttribute{
							MarkdownDescription: "Flood unknown multicast traffic setting for switches, switch stacks or switch templates",
							Computed:            true,
						},
						"igmp_snooping_enabled": schema.BoolAttribute{
							MarkdownDescription: "IGMP snooping setting for switches, switch stacks or switch templates",
							Computed:            true,
						},
						"stacks": schema.SetAttribute{
							MarkdownDescription: "List of switch stack ids for non-template network",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"switch_profiles": schema.SetAttribute{
							MarkdownDescription: "List of switch templates ids for template network",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"switches": schema.SetAttribute{
							MarkdownDescription: "List of switch serials for non-template network",
							ElementType:         types.StringType,
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *SwitchRoutingMulticastDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*MerakiProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *SwitchRoutingMulticastDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	applyProviderMeta(d.client, ctx, req.ProviderMeta)
	var config DataSourceSwitchRoutingMulticast

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", config.Id.String()))

	var res meraki.Res
	var err error

	if !res.Exists() {
		res, err = d.client.Get(config.getPath())
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
			return
		}
	}

	config.fromBody(ctx, res)
	config.Id = config.NetworkId

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", config.Id.ValueString()))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read
