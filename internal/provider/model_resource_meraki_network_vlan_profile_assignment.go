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
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/CiscoDevNet/terraform-provider-meraki/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-meraki"
	"github.com/tidwall/sjson"
)

// Section below is generated&owned by "gen/generator.go". //template:begin types

type NetworkVLANProfileAssignment struct {
	Id               types.String `tfsdk:"id"`
	NetworkId        types.String `tfsdk:"network_id"`
	VlanProfileIname types.String `tfsdk:"vlan_profile_iname"`
	Serials          types.Set    `tfsdk:"serials"`
	StackIds         types.Set    `tfsdk:"stack_ids"`
}

type NetworkVLANProfileAssignmentIdentity struct {
	NetworkId        types.String `tfsdk:"network_id"`
	VlanProfileIname types.String `tfsdk:"vlan_profile_iname"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data NetworkVLANProfileAssignment) getPath() string {
	return fmt.Sprintf("/networks/%v/vlanProfiles/assignments/reassign", url.QueryEscape(data.NetworkId.ValueString()))
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data NetworkVLANProfileAssignment) toBody(ctx context.Context, state NetworkVLANProfileAssignment) string {
	body := ""
	if !data.VlanProfileIname.IsNull() {
		body, _ = sjson.Set(body, "vlanProfile.iname", data.VlanProfileIname.ValueString())
	}
	if !data.Serials.IsNull() {
		var values []string
		data.Serials.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "serials", values)
	} else {
		body, _ = sjson.Set(body, "serials", []interface{}{})
	}
	if !data.StackIds.IsNull() {
		var values []string
		data.StackIds.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "stackIds", values)
	} else {
		body, _ = sjson.Set(body, "stackIds", []interface{}{})
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *NetworkVLANProfileAssignment) fromBody(ctx context.Context, res meraki.Res) {
	if value := res.Get("vlanProfile.iname"); value.Exists() && value.Value() != nil {
		data.VlanProfileIname = types.StringValue(value.String())
	} else {
		data.VlanProfileIname = types.StringNull()
	}
	if value := res.Get("serials"); value.Exists() && value.Value() != nil {
		data.Serials = helpers.GetStringSet(value.Array())
	} else {
		data.Serials = types.SetNull(types.StringType)
	}
	if value := res.Get("stackIds"); value.Exists() && value.Value() != nil {
		data.StackIds = helpers.GetStringSet(value.Array())
	} else {
		data.StackIds = types.SetNull(types.StringType)
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *NetworkVLANProfileAssignment) fromBodyPartial(ctx context.Context, res meraki.Res) {
	if value := res.Get("vlanProfile.iname"); value.Exists() && !data.VlanProfileIname.IsNull() {
		data.VlanProfileIname = types.StringValue(value.String())
	} else {
		data.VlanProfileIname = types.StringNull()
	}
	if value := res.Get("serials"); value.Exists() && !data.Serials.IsNull() {
		data.Serials = helpers.GetStringSet(value.Array())
	} else {
		data.Serials = types.SetNull(types.StringType)
	}
	if value := res.Get("stackIds"); value.Exists() && !data.StackIds.IsNull() {
		data.StackIds = helpers.GetStringSet(value.Array())
	} else {
		data.StackIds = types.SetNull(types.StringType)
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *NetworkVLANProfileAssignment) fromBodyUnknowns(ctx context.Context, res meraki.Res) {
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toIdentity

func (data *NetworkVLANProfileAssignmentIdentity) toIdentity(ctx context.Context, plan *NetworkVLANProfileAssignment) {
	data.NetworkId = plan.NetworkId
	data.VlanProfileIname = plan.VlanProfileIname
}

// End of section. //template:end toIdentity

// Section below is generated&owned by "gen/generator.go". //template:begin fromIdentity

func (data *NetworkVLANProfileAssignment) fromIdentity(ctx context.Context, identity *NetworkVLANProfileAssignmentIdentity) {
	data.NetworkId = identity.NetworkId
	data.VlanProfileIname = identity.VlanProfileIname
}

// End of section. //template:end fromIdentity

// Section below is generated&owned by "gen/generator.go". //template:begin toDestroyBody

func (data NetworkVLANProfileAssignment) toDestroyBody(ctx context.Context) string {
	body := ""
	return body
}

// End of section. //template:end toDestroyBody

func (data NetworkVLANProfileAssignment) getByDevicePath() string {
	return fmt.Sprintf("/networks/%v/vlanProfiles/assignments/byDevice", url.QueryEscape(data.NetworkId.ValueString()))
}

// Keep membership private because the configured serials must exclude stacked switches.
const vlanMembersKey = "vlan_stack_members"

type vlanMembers map[string][]string

func vlanIDs(set types.Set) map[string]bool {
	ids := map[string]bool{}
	for _, v := range set.Elements() {
		ids[v.(types.String).ValueString()] = true
	}
	return ids
}

func (data NetworkVLANProfileAssignment) saveMembers(ctx context.Context, res meraki.Res, private helpers.SetKeyer, diags *diag.Diagnostics) {
	if diags.HasError() {
		return
	}
	members := vlanMembers{}
	stacks := vlanIDs(data.StackIds)
	for _, item := range res.Array() {
		id, serial := item.Get("stack.id").String(), item.Get("serial").String()
		if stacks[id] && serial != "" {
			members[id] = append(members[id], serial)
		}
	}
	raw, _ := json.Marshal(members)
	diags.Append(private.SetKey(ctx, vlanMembersKey, raw)...)
}

// Only imports own every assignment on the profile. After a stack disappears,
// its last observed members are candidates only while individually assigned.
func (data *NetworkVLANProfileAssignment) refreshAssignments(res meraki.Res, raw []byte, importing bool) error {
	if !res.IsArray() {
		return fmt.Errorf("expected a byDevice assignment array")
	}
	members := vlanMembers{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &members); err != nil {
			return err
		}
	}
	serials, stacks := vlanIDs(data.Serials), vlanIDs(data.StackIds)
	liveStacks := map[string]bool{}
	// A stack row takes precedence over any stale standalone row.
	stacked := map[string]bool{}
	for _, item := range res.Array() {
		if id := item.Get("stack.id").String(); id != "" {
			liveStacks[id] = true
			stacked[item.Get("serial").String()] = true
		}
	}
	for id := range stacks {
		if liveStacks[id] {
			continue
		}
		if len(members[id]) == 0 {
			return fmt.Errorf("stack %s disappeared without recorded membership; verify its former assignments manually", id)
		}
		for _, serial := range members[id] {
			serials[serial] = true
		}
	}
	var devices, groups []attr.Value
	for _, item := range res.Array() {
		if item.Get("vlanProfile.iname").String() != data.VlanProfileIname.ValueString() {
			continue
		}
		if id := item.Get("stack.id").String(); id != "" {
			if liveStacks[id] && (importing || stacks[id]) {
				groups = append(groups, types.StringValue(id))
				delete(liveStacks, id)
			}
			continue
		}
		if serial := item.Get("serial").String(); serial != "" && !stacked[serial] && (importing || serials[serial]) {
			devices = append(devices, types.StringValue(serial))
		}
	}
	if len(devices) > 0 || !data.Serials.IsNull() {
		data.Serials = types.SetValueMust(types.StringType, devices)
	}
	if len(groups) > 0 || !data.StackIds.IsNull() {
		data.StackIds = types.SetValueMust(types.StringType, groups)
	}
	return nil
}

// The caller has already refreshed state against byDevice.
func (data NetworkVLANProfileAssignment) toRemovedBody(state NetworkVLANProfileAssignment) string {
	removed := func(previous, planned types.Set) []string {
		keep := vlanIDs(planned)
		values := []string{}
		for _, v := range previous.Elements() {
			id := v.(types.String).ValueString()
			if !keep[id] {
				values = append(values, id)
			}
		}
		return values
	}
	serials := removed(state.Serials, data.Serials)
	stacks := removed(state.StackIds, data.StackIds)
	if len(serials)+len(stacks) == 0 {
		return ""
	}
	body, _ := sjson.Set("", "vlanProfile.iname", "Default")
	body, _ = sjson.Set(body, "serials", serials)
	body, _ = sjson.Set(body, "stackIds", stacks)
	return body
}
