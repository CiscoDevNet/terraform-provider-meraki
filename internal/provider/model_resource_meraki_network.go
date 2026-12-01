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
	"net/url"

	"github.com/CiscoDevNet/terraform-provider-meraki/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-meraki"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type Network struct {
	Id                types.String `tfsdk:"id"`
	OrganizationId    types.String `tfsdk:"organization_id"`
	CopyFromNetworkId types.String `tfsdk:"copy_from_network_id"`
	Name              types.String `tfsdk:"name"`
	Notes             types.String `tfsdk:"notes"`
	TimeZone          types.String `tfsdk:"time_zone"`
	ProductTypes      types.Set    `tfsdk:"product_types"`
	Tags              types.Set    `tfsdk:"tags"`
}

type NetworkIdentity struct {
	OrganizationId types.String `tfsdk:"organization_id"`
	Id             types.String `tfsdk:"id"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data Network) getPath() string {
	return fmt.Sprintf("/organizations/%v/networks", url.QueryEscape(data.OrganizationId.ValueString()))
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data Network) toBody(ctx context.Context, state Network) string {
	body := ""
	if !data.CopyFromNetworkId.IsNull() {
		body, _ = sjson.Set(body, "copyFromNetworkId", data.CopyFromNetworkId.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	if !data.Notes.IsNull() {
		body, _ = sjson.Set(body, "notes", data.Notes.ValueString())
	}
	if !data.TimeZone.IsNull() {
		body, _ = sjson.Set(body, "timeZone", data.TimeZone.ValueString())
	}
	if !data.ProductTypes.IsNull() {
		var values []string
		data.ProductTypes.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "productTypes", values)
	}
	if !data.Tags.IsNull() {
		var values []string
		data.Tags.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "tags", values)
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *Network) fromBody(ctx context.Context, res meraki.Res) {
	if value := res.Get("copyFromNetworkId"); value.Exists() && value.Value() != nil {
		data.CopyFromNetworkId = types.StringValue(value.String())
	} else {
		data.CopyFromNetworkId = types.StringNull()
	}
	if value := res.Get("name"); value.Exists() && value.Value() != nil {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("notes"); value.Exists() && value.Value() != nil {
		data.Notes = types.StringValue(value.String())
	} else {
		data.Notes = types.StringNull()
	}
	if value := res.Get("timeZone"); value.Exists() && value.Value() != nil {
		data.TimeZone = types.StringValue(value.String())
	} else {
		data.TimeZone = types.StringNull()
	}
	if value := res.Get("productTypes"); value.Exists() && value.Value() != nil {
		data.ProductTypes = helpers.GetStringSet(value.Array())
	} else {
		data.ProductTypes = types.SetNull(types.StringType)
	}
	if value := res.Get("tags"); value.Exists() && value.Value() != nil {
		data.Tags = helpers.GetStringSet(value.Array())
	} else {
		data.Tags = types.SetNull(types.StringType)
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *Network) fromBodyPartial(ctx context.Context, res meraki.Res) {
	if value := res.Get("copyFromNetworkId"); value.Exists() && !data.CopyFromNetworkId.IsNull() {
		data.CopyFromNetworkId = types.StringValue(value.String())
	} else {
		data.CopyFromNetworkId = types.StringNull()
	}
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("notes"); value.Exists() && !data.Notes.IsNull() {
		data.Notes = types.StringValue(value.String())
	} else {
		data.Notes = types.StringNull()
	}
	if value := res.Get("timeZone"); value.Exists() && !data.TimeZone.IsNull() {
		data.TimeZone = types.StringValue(value.String())
	} else {
		data.TimeZone = types.StringNull()
	}
	if value := res.Get("productTypes"); value.Exists() && !data.ProductTypes.IsNull() {
		data.ProductTypes = helpers.GetStringSet(value.Array())
	} else {
		data.ProductTypes = types.SetNull(types.StringType)
	}
	if value := res.Get("tags"); value.Exists() && !data.Tags.IsNull() {
		data.Tags = helpers.GetStringSet(value.Array())
	} else {
		data.Tags = types.SetNull(types.StringType)
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *Network) fromBodyUnknowns(ctx context.Context, res meraki.Res) {
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toIdentity

func (data *NetworkIdentity) toIdentity(ctx context.Context, plan *Network) {
	data.OrganizationId = plan.OrganizationId
	data.Id = plan.Id
}

// End of section. //template:end toIdentity

// Section below is generated&owned by "gen/generator.go". //template:begin fromIdentity

func (data *Network) fromIdentity(ctx context.Context, identity *NetworkIdentity) {
	data.OrganizationId = identity.OrganizationId
	data.Id = identity.Id
}

// End of section. //template:end fromIdentity

// Section below is generated&owned by "gen/generator.go". //template:begin toDestroyBody

func (data Network) toDestroyBody(ctx context.Context) string {
	body := ""
	return body
}

// End of section. //template:end toDestroyBody
