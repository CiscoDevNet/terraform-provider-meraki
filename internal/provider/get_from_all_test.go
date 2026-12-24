// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-meraki"
)

func TestGetFromAllMissingID(t *testing.T) {
	ctx := context.Background()
	for _, body := range []string{`[]`, `[{"id":"other"}]`, `{"items":[]}`, `{"items":[{"id":"other"}]}`} {
		t.Run(body, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, body)
			}))
			defer srv.Close()
			client, err := meraki.NewClient("test", func(c *meraki.Client) { c.BaseUrl = srv.URL })
			if err != nil {
				t.Fatal(err)
			}
			id, network := types.StringValue("target"), types.StringValue("network")

			r := &SwitchPortScheduleResource{client: &client}
			var schema resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &schema)
			var identity resource.IdentitySchemaResponse
			r.IdentitySchema(ctx, resource.IdentitySchemaRequest{}, &identity)
			state := tfsdk.State{Schema: schema.Schema}
			if d := state.Set(ctx, &SwitchPortSchedule{Id: id, NetworkId: network}); d.HasError() {
				t.Fatal(d)
			}
			resp := resource.ReadResponse{State: state, Identity: &tfsdk.ResourceIdentity{Schema: identity.IdentitySchema}}
			r.Read(ctx, resource.ReadRequest{State: state}, &resp)
			if resp.Diagnostics.HasError() {
				t.Error(resp.Diagnostics)
			}
			if !resp.State.Raw.IsNull() {
				t.Error("missing schedule retained in resource state")
			}

			ds := &SwitchPortScheduleDataSource{client: &client}
			var dsSchema datasource.SchemaResponse
			ds.Schema(ctx, datasource.SchemaRequest{}, &dsSchema)
			input := tfsdk.State{Schema: dsSchema.Schema}
			if d := input.Set(ctx, &DataSourceSwitchPortSchedule{Id: id, NetworkId: network}); d.HasError() {
				t.Fatal(d)
			}
			result := datasource.ReadResponse{State: tfsdk.State{Schema: dsSchema.Schema}}
			ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Raw: input.Raw, Schema: input.Schema}}, &result)
			if !result.Diagnostics.HasError() || result.Diagnostics.Errors()[0].Detail() != "Failed to find object with ID: target" {
				t.Error("expected missing schedule diagnostic")
			}
		})
	}
}
