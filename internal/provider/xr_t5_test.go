package provider

// GORUNUR TEST — parca t5 (İŞ-20261201-20, data gyro_external_ref). Bu dosyayi DEGISTIRME. xrvMock: xr_t4_test.go

import (
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccXRExternalRefDataSourceT5(t *testing.T) {
	x := &xrvMock{refs: map[int64]string{17200: "crm-1"}}
	srv := httptest.NewServer(x)
	defer srv.Close()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: xrvProvider(srv.URL) + "data \"gyro_external_ref\" \"c\" {\n  external_ref = \"crm-1\"\n}\n",
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.gyro_external_ref.c", "service_id", "17200"),
					resource.TestCheckResourceAttr("data.gyro_external_ref.c", "type", "server"),
					resource.TestCheckResourceAttr("data.gyro_external_ref.c", "status", "active"),
					resource.TestCheckResourceAttr("data.gyro_external_ref.c", "product_line", "cloud_server"),
				)},
		},
	})
}
