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

package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/netascode/go-meraki"
)

func TestNetworkGroupPolicyUpdatePreservesImportedIdentity(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, "{}")
	}))
	defer server.Close()

	client, err := meraki.NewClient("test", meraki.BaseUrl(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	policy := &NetworkGroupPolicyResource{client: &client}
	var schema resource.SchemaResponse
	policy.Schema(ctx, resource.SchemaRequest{}, &schema)
	var identitySchema resource.IdentitySchemaResponse
	policy.IdentitySchema(ctx, resource.IdentitySchemaRequest{}, &identitySchema)

	state := tfsdk.State{Schema: schema.Schema}
	identity := tfsdk.ResourceIdentity{Schema: identitySchema.IdentitySchema}
	identity.Raw = tftypes.NewValue(identitySchema.IdentitySchema.Type().TerraformType(ctx), nil)
	original := NetworkGroupPolicyIdentity{
		NetworkId:   types.StringValue("L_123"),
		Id:          types.StringValue("117"),
		ForceDelete: types.BoolValue(false),
	}
	if diags := identity.Set(ctx, &original); diags.HasError() {
		t.Fatal(diags)
	}
	value := NetworkGroupPolicy{
		NetworkId:                            original.NetworkId,
		Id:                                   original.Id,
		ForceDelete:                          original.ForceDelete,
		Name:                                 types.StringValue("Before"),
		ContentFilteringAllowedUrlPatterns:   types.SetNull(types.StringType),
		ContentFilteringBlockedUrlCategories: types.SetNull(types.StringType),
		ContentFilteringBlockedUrlPatterns:   types.SetNull(types.StringType),
	}
	if diags := state.Set(ctx, &value); diags.HasError() {
		t.Fatal(diags)
	}
	plan := tfsdk.Plan{Schema: schema.Schema}
	value.Name = types.StringValue("After")
	if diags := plan.Set(ctx, &value); diags.HasError() {
		t.Fatal(diags)
	}
	updatedIdentity := identity
	response := resource.UpdateResponse{State: state, Identity: &updatedIdentity}
	policy.Update(ctx, resource.UpdateRequest{Plan: plan, State: state, Identity: &identity}, &response)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}
	var got NetworkGroupPolicyIdentity
	if diags := response.Identity.Get(ctx, &got); diags.HasError() {
		t.Fatal(diags)
	}
	if !got.ForceDelete.Equal(original.ForceDelete) {
		t.Errorf("force_delete identity = %s, want %s", got.ForceDelete, original.ForceDelete)
	}
}

func TestNetworkGroupPolicyIdentityDoesNotOverwriteManagedForceDelete(t *testing.T) {
	ctx := context.Background()
	identity := &NetworkGroupPolicyIdentity{
		NetworkId:   types.StringValue("L_123"),
		Id:          types.StringValue("117"),
		ForceDelete: types.BoolValue(true),
	}
	managed := &NetworkGroupPolicy{ForceDelete: types.BoolValue(false)}
	managed.fromIdentity(ctx, identity)
	if !managed.ForceDelete.Equal(types.BoolValue(false)) {
		t.Fatalf("managed force_delete = %s, want false", managed.ForceDelete)
	}
	imported := &NetworkGroupPolicy{ForceDelete: types.BoolNull()}
	imported.fromIdentity(ctx, identity)
	if !imported.ForceDelete.Equal(types.BoolValue(true)) {
		t.Fatalf("import force_delete = %s, want true", imported.ForceDelete)
	}
}
