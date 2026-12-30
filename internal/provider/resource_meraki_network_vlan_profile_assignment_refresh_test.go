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

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-meraki"
	"github.com/tidwall/gjson"
)

func vlanSet(values ...string) types.Set {
	s, _ := types.SetValueFrom(context.Background(), types.StringType, values)
	return s
}

func TestVLANAssignmentRefresh(t *testing.T) {
	state := NetworkVLANProfileAssignment{VlanProfileIname: types.StringValue("team"), Serials: vlanSet("A"), StackIds: vlanSet("old")}
	live := meraki.Res{Result: gjson.Parse(`[
{"serial":"A","vlanProfile":{"iname":"team"}},
{"serial":"extra","vlanProfile":{"iname":"team"}},
{"serial":"B","stack":{"id":"new"},"vlanProfile":{"iname":"team"}}
]`)}
	for range 2 {
		if err := state.refreshAssignments(live, []byte(`{"old":["B"]}`), false); err != nil {
			t.Fatal(err)
		}
		if !state.Serials.Equal(vlanSet("A")) || len(state.StackIds.Elements()) != 0 {
			t.Fatalf("adopted unrelated assignments: %+v", state)
		}
	}
}

type vlanPrivate map[string][]byte

func (p vlanPrivate) SetKey(_ context.Context, key string, value []byte) diag.Diagnostics {
	p[key] = value
	return nil
}

func TestVLANAssignmentDisbandedStack(t *testing.T) {
	state := NetworkVLANProfileAssignment{VlanProfileIname: types.StringValue("team"), StackIds: vlanSet("old")}
	before := meraki.Res{Result: gjson.Parse(`[
{"serial":"A","stack":{"id":"old"},"vlanProfile":{"iname":"team"}},
{"serial":"B","stack":{"id":"old"},"vlanProfile":{"iname":"team"}},
{"serial":"C","stack":{"id":"old"},"vlanProfile":{"iname":"team"}},
{"serial":"D","stack":{"id":"old"},"vlanProfile":{"iname":"team"}},
{"serial":"extra","stack":{"id":"other"},"vlanProfile":{"iname":"team"}}
]`)}
	if err := state.refreshAssignments(before, nil, false); err != nil {
		t.Fatal(err)
	}
	empty := NetworkVLANProfileAssignment{}
	if got := gjson.Get(empty.toRemovedBody(state), "stackIds").Raw; got != `["old"]` {
		t.Fatal(got)
	}
	private := vlanPrivate{}
	var diagnostics diag.Diagnostics
	state.saveMembers(context.Background(), before, private, &diagnostics)
	after := meraki.Res{Result: gjson.Parse(`[
{"serial":"A","vlanProfile":{"iname":"team"}},
{"serial":"B","vlanProfile":{"iname":"team"}},
{"serial":"C","vlanProfile":{"iname":"changed"}},
{"serial":"D","stack":{"id":"other"},"vlanProfile":{"iname":"team"}},
{"serial":"extra","vlanProfile":{"iname":"team"}}
]`)}
	if err := state.refreshAssignments(after, nil, false); err == nil {
		t.Fatal("missing history accepted")
	}
	if err := state.refreshAssignments(after, private[vlanMembersKey], false); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		plan NetworkVLANProfileAssignment
		want string
	}{
		{empty, `["A","B"]`},
		{NetworkVLANProfileAssignment{Serials: vlanSet("A")}, `["B"]`},
		{NetworkVLANProfileAssignment{Serials: vlanSet("A", "B")}, ""},
	} {
		body := tc.plan.toRemovedBody(state)
		if tc.want == "" && body != "" || tc.want != "" && (gjson.Get(body, "serials").Raw != tc.want || gjson.Get(body, "stackIds").Raw != "[]" || gjson.Get(body, "vlanProfile.iname").String() != "Default") {
			t.Fatalf("wanted serials %s, got %s", tc.want, body)
		}
	}
	imported := NetworkVLANProfileAssignment{VlanProfileIname: state.VlanProfileIname}
	if err := imported.refreshAssignments(after, nil, true); err != nil || !imported.Serials.Equal(vlanSet("A", "B", "extra")) || !imported.StackIds.Equal(vlanSet("other")) {
		t.Fatalf("import: %+v %v", imported, err)
	}
}

func TestVLANAssignmentConflictingRows(t *testing.T) {
	state := NetworkVLANProfileAssignment{VlanProfileIname: types.StringValue("team"), StackIds: vlanSet("old"), Serials: vlanSet("B")}
	live := meraki.Res{Result: gjson.Parse(`[
{"serial":"A","vlanProfile":{"iname":"team"}},
{"serial":"A","stack":{"id":"new"},"vlanProfile":{"iname":"other"}},
{"serial":"B","stack":{"id":"new"},"vlanProfile":{"iname":"team"}},
{"serial":"B","vlanProfile":{"iname":"team"}}
]`)}
	if err := state.refreshAssignments(live, []byte(`{"old":["A"]}`), false); err != nil {
		t.Fatal(err)
	}
	if body := (NetworkVLANProfileAssignment{}).toRemovedBody(state); body != "" {
		t.Fatalf("would reset stacked serials: %s", body)
	}
}
