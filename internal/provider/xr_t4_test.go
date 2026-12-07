package provider

// GORUNUR TEST — parca t4 (İŞ-20261201-20, gyro_service_external_ref). Bu dosyayi DEGISTIRME.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// xrvMock: services 17200 and 17201 exist; refs map service id -> ref.
type xrvMock struct {
	mu   sync.Mutex
	refs map[int64]string
}

func (x *xrvMock) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	x.mu.Lock()
	defer x.mu.Unlock()
	p := strings.TrimPrefix(r.URL.Path, "/api/v1/client/")
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	var sid int64
	if _, err := fmt.Sscanf(p, "cloud/services/%d/external_ref", &sid); err == nil {
		if sid != 17200 && sid != 17201 {
			jsonErr(w, 404, "service_not_found", "x")
			return
		}
		switch r.Method {
		case "PUT":
			ref, _ := body["external_ref"].(string)
			for k, v := range x.refs {
				if v == ref && k != sid {
					jsonErr(w, 409, "external_ref_exists", "This external_ref is already used by another service.")
					return
				}
			}
			x.refs[sid] = ref
		case "DELETE":
			delete(x.refs, sid)
		}
		var v any
		if ref, has := x.refs[sid]; has {
			v = ref
		}
		jsonOut(w, 200, map[string]any{"service_id": sid, "external_ref": v})
		return
	}
	if ref, isFind := strings.CutPrefix(p, "cloud/external-refs/"); isFind {
		for k, v := range x.refs {
			if v == ref {
				jsonOut(w, 200, map[string]any{"external_ref": v, "service_id": k, "type": "server", "status": "active", "product_line": "cloud_server"})
				return
			}
		}
		jsonErr(w, 404, "external_ref_not_found", "No service has this external_ref.")
		return
	}
	jsonErr(w, 404, "not_found", p)
}

func xrvProvider(url string) string {
	return fmt.Sprintf("provider \"gyro\" {\n  endpoint = %q\n  token    = \"wck_testA\"\n}\n", url+"/api/v1/client")
}

func TestAccXRServiceExternalRefT4(t *testing.T) {
	x := &xrvMock{refs: map[int64]string{}}
	srv := httptest.NewServer(x)
	defer srv.Close()
	cfg := func(ref string) string {
		return xrvProvider(srv.URL) + fmt.Sprintf("resource \"gyro_service_external_ref\" \"a\" {\n  service_id   = 17200\n  external_ref = %q\n}\n", ref)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy: func(*terraform.State) error {
			if _, has := x.refs[17200]; has {
				return fmt.Errorf("ref not deleted on destroy: %v", x.refs)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{Config: cfg("crm-1"), Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("gyro_service_external_ref.a", "id", "17200"),
				resource.TestCheckResourceAttr("gyro_service_external_ref.a", "external_ref", "crm-1"),
				func(*terraform.State) error {
					if x.refs[17200] != "crm-1" {
						return fmt.Errorf("api: %v", x.refs)
					}
					return nil
				})},
			{Config: cfg("crm-2"), Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("gyro_service_external_ref.a", "external_ref", "crm-2"),
				func(*terraform.State) error {
					if x.refs[17200] != "crm-2" {
						return fmt.Errorf("api: %v", x.refs)
					}
					return nil
				})},
			{ResourceName: "gyro_service_external_ref.a", ImportState: true, ImportStateId: "ref/crm-2", ImportStateVerify: true},
			{ResourceName: "gyro_service_external_ref.a", ImportState: true, ImportStateId: "17200", ImportStateVerify: true},
		},
	})
}
