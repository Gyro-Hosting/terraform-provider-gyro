package client

// GORUNUR TEST — parca t1 (İŞ-20261201-20, external_ref istemcisi). Bu dosyayi DEGISTIRME.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestXRClientT1(t *testing.T) {
	var seen []string
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		seen = append(seen, r.Method+" "+r.URL.Path)
		bodies = append(bodies, string(b))
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/v1/client/cloud/external-refs/nope":
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"error":{"code":"external_ref_not_found","message":"x"}}`))
		case r.URL.Path == "/api/v1/client/cloud/external-refs/crm-1":
			_, _ = w.Write([]byte(`{"data":{"external_ref":"crm-1","service_id":5,"type":"server","status":"active","product_line":"cloud_server"}}`))
		case r.Method == "DELETE" || r.Method == "GET":
			_, _ = w.Write([]byte(`{"data":{"service_id":5,"external_ref":null}}`))
		default:
			var in map[string]any
			_ = json.Unmarshal(b, &in)
			out, _ := json.Marshal(map[string]any{"data": map[string]any{"service_id": 5, "external_ref": in["external_ref"]}})
			_, _ = w.Write(out)
		}
	}))
	defer srv.Close()
	c := New(srv.URL+"/api/v1/client", "wck_test", "test")
	ctx := context.Background()

	g, err := c.ServiceExternalRef(ctx, 5)
	if err != nil || g.ServiceID != 5 || g.ExternalRef != nil {
		t.Fatalf("get: %+v %v", g, err)
	}
	p, err := c.SetServiceExternalRef(ctx, 5, "crm-1")
	if err != nil || p.ExternalRef == nil || *p.ExternalRef != "crm-1" {
		t.Fatalf("set: %+v %v", p, err)
	}
	if err := c.DeleteServiceExternalRef(ctx, 5); err != nil {
		t.Fatalf("delete: %v", err)
	}
	f, err := c.FindByExternalRef(ctx, "crm-1")
	if err != nil || f.ServiceID != 5 || f.Type != "server" || f.Status != "active" || f.ProductLine != "cloud_server" || f.ExternalRef != "crm-1" {
		t.Fatalf("find: %+v %v", f, err)
	}
	if _, err := c.FindByExternalRef(ctx, "nope"); !IsNotFound(err) || !HasCode(err, "external_ref_not_found") {
		t.Fatalf("find 404: %v", err)
	}
	want := []string{
		"GET /api/v1/client/cloud/services/5/external_ref",
		"PUT /api/v1/client/cloud/services/5/external_ref",
		"DELETE /api/v1/client/cloud/services/5/external_ref",
		"GET /api/v1/client/cloud/external-refs/crm-1",
		"GET /api/v1/client/cloud/external-refs/nope",
	}
	for i, w := range want {
		if i >= len(seen) || seen[i] != w {
			t.Fatalf("call %d: want %q, got %v", i, w, seen)
		}
	}
	if bodies[1] != `{"external_ref":"crm-1"}` {
		t.Fatalf("PUT body: %s", bodies[1])
	}
	for _, s := range []string{"a", "crm-1042", "A.b_c:d-9"} {
		if !ValidExternalRef(s) {
			t.Fatalf("valid %q", s)
		}
	}
	for _, s := range []string{"", "a b", "a/b"} {
		if ValidExternalRef(s) {
			t.Fatalf("invalid %q", s)
		}
	}
}
