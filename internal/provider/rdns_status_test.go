package provider

// GORUNUR test p3 (Mimar, IS-20261213-06 gcptr-yuz). BU DOSYAYI DEGISTIRME.

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRdnsStatusErrorField(t *testing.T) {
	var resp resource.SchemaResponse
	(&serverRdnsResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)
	a, ok := resp.Schema.Attributes["error"].(schema.StringAttribute)
	if !ok || !a.Computed || a.Required || a.Optional {
		t.Fatalf("error must be a computed string attribute: %#v", resp.Schema.Attributes["error"])
	}
	h, e := "mail.gyroproje.com", "hostname_reserved"
	m := serverRdnsModel{ServerID: types.Int64Value(7), IP: types.StringValue("203.0.113.10")}
	(&serverRdnsResource{}).apply(&m, &rdnsEntry{IP: "203.0.113.10", Hostname: &h, Status: "error", Error: &e})
	if m.Status.ValueString() != "error" || m.Error.ValueString() != "hostname_reserved" || m.ID.ValueString() != "7/203.0.113.10" {
		t.Fatalf("apply: %v %v %v", m.Status, m.Error, m.ID)
	}
}
