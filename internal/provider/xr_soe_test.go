package provider

// SOE 07.12 (İŞ-20261201-20, kapı bulguları): dot-only refs refused, gyro_server import of a
// non-server ref refused, create keeps the configured external_ref when the API does not return it.

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccXRDotRefsRefused(t *testing.T) {
	_, prov := mock(t)
	steps := []resource.TestStep{}
	for _, ref := range []string{".", ".."} {
		steps = append(steps,
			resource.TestStep{Config: prov + fmt.Sprintf(`data "gyro_external_ref" "x" { external_ref = %q }`, ref), ExpectError: regexp.MustCompile(`(?s)external_ref.*value must be none of`)},
			resource.TestStep{Config: prov + fmt.Sprintf(`resource "gyro_service_external_ref" "x" {
  service_id   = 1000
  external_ref = %q
}`, ref), PlanOnly: true, ExpectError: regexp.MustCompile(`value must be none of`)},
			resource.TestStep{Config: xrServerCfg(prov, ref), PlanOnly: true, ExpectError: regexp.MustCompile(`value must be none of`)},
		)
	}
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: steps})
}

func TestAccXRServerImportNotServer(t *testing.T) {
	m, prov := mock(t)
	m.AddForeignExternalRef(1, "crm-s3", 5555, "special", "storage")
	m.AddForeignExternalRef(1, "crm-ded", 5556, "server", "dedicated_server")
	m.AddForeignExternalRef(2, "crm-other", 5557, "server", "cloud_server") // another account: not found
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: xrServerCfg(prov, "-"), ResourceName: "gyro_server.web", ImportState: true, ImportStateId: "ref/crm-s3",
				ExpectError: regexp.MustCompile(`(?s)Not a cloud server.*service 5555 of type "special".*gyro_service_external_ref`)},
			{Config: xrServerCfg(prov, "-"), ResourceName: "gyro_server.web", ImportState: true, ImportStateId: "ref/crm-ded",
				ExpectError: regexp.MustCompile(`(?s)Not a cloud server.*dedicated_server`)},
			{Config: xrServerCfg(prov, "-"), ResourceName: "gyro_server.web", ImportState: true, ImportStateId: "ref/crm-other",
				ExpectError: regexp.MustCompile(`external_ref_not_found`)},
			{Config: xrServerCfg(prov, "-"), ResourceName: "gyro_server.web", ImportState: true, ImportStateId: "ref/..",
				ExpectError: regexp.MustCompile(`not a valid external_ref`)},
		},
	})
}

func xrStateID(s *terraform.State) (int64, error) {
	return strconv.ParseInt(s.RootModule().Resources["gyro_server.web"].Primary.ID, 10, 64)
}

// The order does not attach the ref (API answer without external_ref): create sets it with PUT, no inconsistent result.
func TestAccXRServerCreateRefNotReturned(t *testing.T) {
	m, prov := mock(t)
	m.ExtRefCreateIgnored = true
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: xrServerCfg(prov, "crm-srv-9"), Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("gyro_server.web", "external_ref", "crm-srv-9"),
				func(s *terraform.State) error {
					id, err := xrStateID(s)
					if err != nil {
						return err
					}
					if got := m.ExternalRef(id); got != "crm-srv-9" {
						return fmt.Errorf("api external_ref = %q, want crm-srv-9 (set after create)", got)
					}
					if m.OrderCount() != 1 {
						return fmt.Errorf("orders: %d, want 1", m.OrderCount())
					}
					return nil
				})},
		},
	})
}

// The ref cannot be set at all: apply still succeeds (warning), state keeps the configured value, next plan shows the difference.
func TestAccXRServerCreateRefPutFails(t *testing.T) {
	m, prov := mock(t)
	m.ExtRefCreateIgnored = true
	m.ExtRefPutFails = true
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: xrServerCfg(prov, "crm-srv-8"), ExpectNonEmptyPlan: true, Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("gyro_server.web", "external_ref", "crm-srv-8"),
				func(s *terraform.State) error {
					id, err := xrStateID(s)
					if err != nil {
						return err
					}
					if got := m.ExternalRef(id); got != "" {
						return fmt.Errorf("api external_ref = %q, want empty", got)
					}
					if m.OrderCount() != 1 {
						return fmt.Errorf("orders: %d, want 1", m.OrderCount())
					}
					return nil
				})},
		},
	})
}

// A ref with ':' is looked up with GET cloud/services?external_ref= (the live web server does not route
// cloud/external-refs/a:b to the API; the mock answers that path with a 404 HTML page like the live one).
func TestAccXRColonRefLookup(t *testing.T) {
	m, prov := mock(t)
	m.AddForeignExternalRef(1, "crm:s3", 5555, "special", "storage")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: xrServerCfg(prov, "crm:srv-1"), Check: resource.TestCheckResourceAttr("gyro_server.web", "external_ref", "crm:srv-1")},
			{Config: xrServerCfg(prov, "crm:srv-1") + `
data "gyro_external_ref" "srv" { external_ref = "crm:srv-1" }
data "gyro_external_ref" "s3" { external_ref = "crm:s3" }
`, Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrPair("data.gyro_external_ref.srv", "service_id", "gyro_server.web", "id"),
				resource.TestCheckResourceAttr("data.gyro_external_ref.srv", "type", "server"),
				resource.TestCheckResourceAttr("data.gyro_external_ref.s3", "service_id", "5555"),
				resource.TestCheckResourceAttr("data.gyro_external_ref.s3", "product_line", "storage"),
				func(*terraform.State) error {
					if m.ListCalls == 0 {
						return fmt.Errorf("list filter not used for a ref with ':'")
					}
					return nil
				})},
			{ResourceName: "gyro_server.web", ImportState: true, ImportStateId: "ref/crm:srv-1", ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"ssh_key_ids", "user_data", "confirm_order", "image"}},
			{ResourceName: "gyro_server.web", ImportState: true, ImportStateId: "ref/crm:s3", ExpectError: regexp.MustCompile(`Not a cloud server`)},
			{Config: xrServerCfg(prov, "crm:srv-1") + `data "gyro_external_ref" "none" { external_ref = "crm:none" }`, ExpectError: regexp.MustCompile(`external_ref_not_found`)},
		},
	})
}
