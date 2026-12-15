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
	_ datasource.DataSource              = &OrganizationSNMPDataSource{}
	_ datasource.DataSourceWithConfigure = &OrganizationSNMPDataSource{}
)

func NewOrganizationSNMPDataSource() datasource.DataSource {
	return &OrganizationSNMPDataSource{}
}

type OrganizationSNMPDataSource struct {
	client *meraki.Client
}

func (d *OrganizationSNMPDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_snmp"
}

func (d *OrganizationSNMPDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source can read the `Organization SNMP` configuration.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object",
				Computed:            true,
			},
			"organization_id": schema.StringAttribute{
				MarkdownDescription: "Organization ID",
				Required:            true,
			},
			"v2c_enabled": schema.BoolAttribute{
				MarkdownDescription: "Boolean indicating whether SNMP version 2c is enabled for the organization.",
				Computed:            true,
			},
			"v3_auth_mode": schema.StringAttribute{
				MarkdownDescription: "The SNMP version 3 authentication mode. Can be either `MD5` or `SHA`.",
				Computed:            true,
			},
			"v3_auth_pass": schema.StringAttribute{
				MarkdownDescription: "The SNMP version 3 authentication password. Must be at least 8 characters if specified.",
				Computed:            true,
				Sensitive:           true,
			},
			"v3_auth_pass_wo": schema.StringAttribute{
				MarkdownDescription: "Write-only attribute.",
				Computed:            true,
			},
			"v3_auth_pass_wo_version": schema.Int64Attribute{
				MarkdownDescription: "Version of v3_auth_pass_wo.",
				Computed:            true,
			},
			"v3_enabled": schema.BoolAttribute{
				MarkdownDescription: "Boolean indicating whether SNMP version 3 is enabled for the organization.",
				Computed:            true,
			},
			"v3_priv_mode": schema.StringAttribute{
				MarkdownDescription: "The SNMP version 3 privacy mode. Can be either `DES` or `AES128`.",
				Computed:            true,
			},
			"v3_priv_pass": schema.StringAttribute{
				MarkdownDescription: "The SNMP version 3 privacy password. Must be at least 8 characters if specified.",
				Computed:            true,
				Sensitive:           true,
			},
			"v3_priv_pass_wo": schema.StringAttribute{
				MarkdownDescription: "Write-only attribute.",
				Computed:            true,
			},
			"v3_priv_pass_wo_version": schema.Int64Attribute{
				MarkdownDescription: "Version of v3_priv_pass_wo.",
				Computed:            true,
			},
			"peer_ips": schema.SetAttribute{
				MarkdownDescription: "The list of IPv4 addresses that are allowed to access the SNMP server.",
				ElementType:         types.StringType,
				Computed:            true,
			},
		},
	}
}

func (d *OrganizationSNMPDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*MerakiProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *OrganizationSNMPDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	applyProviderMeta(d.client, ctx, req.ProviderMeta)
	var config DataSourceOrganizationSNMP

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
	config.Id = config.OrganizationId

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", config.Id.ValueString()))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read
