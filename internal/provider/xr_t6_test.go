package provider

// GORUNUR TEST — parca t6 (İŞ-20261201-20, gyro_server.external_ref). Bu dosyayi DEGISTIRME.

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func xrServerCfg(prov, ref string) string {
	line := ""
	if ref != "-" {
		line = fmt.Sprintf("  external_ref  = %q\n", ref)
	}
	return prov + `
resource "gyro_server" "web" {
  plan          = "eko-2-4"
  region        = "eu-de-1"
  image         = "debian-12"
  hostname      = "web-1.example.com"
  confirm_order = true
` + line + "}\n"
}

func TestAccXRServerExternalRefT6(t *testing.T) {
	m, prov := mock(t)
	var sid int64
	apiRef := func(want string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			id, err := strconv.ParseInt(s.RootModule().Resources["gyro_server.web"].Primary.ID, 10, 64)
			if err != nil {
				return err
			}
			sid = id
			if got := m.ExternalRef(id); got != want {
				return fmt.Errorf("api external_ref = %q, want %q", got, want)
			}
			return nil
		}
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: xrServerCfg(prov, "crm-srv-1"), Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("gyro_server.web", "external_ref", "crm-srv-1"), apiRef("crm-srv-1"))},
			{Config: xrServerCfg(prov, "crm-srv-2"), Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("gyro_server.web", "external_ref", "crm-srv-2"), apiRef("crm-srv-2"),
				func(*terraform.State) error {
					if m.OrderCount() != 1 {
						return fmt.Errorf("orders: %d (in place change must not order again)", m.OrderCount())
					}
					return nil
				})},
			{ResourceName: "gyro_server.web", ImportState: true, ImportStateId: "ref/crm-srv-2", ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"ssh_key_ids", "user_data", "confirm_order", "image"}},
			{Config: xrServerCfg(prov, ""), Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("gyro_server.web", "external_ref", ""), apiRef(""))},
		},
	})
	_ = sid
}
