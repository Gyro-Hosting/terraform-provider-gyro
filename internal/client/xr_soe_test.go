package client

// SOE 07.12 (İŞ-20261201-20, kapı bulgusu): "." and ".." are refused before any request.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestXRDotRefsRefused(t *testing.T) {
	for _, s := range []string{".", ".."} {
		if ValidExternalRef(s) {
			t.Errorf("ValidExternalRef(%q) = true, want false", s)
		}
	}
	for _, s := range []string{"a.b", "...", "..a", ".a", "crm-1042", "x:y_z"} {
		if !ValidExternalRef(s) {
			t.Errorf("ValidExternalRef(%q) = false, want true", s)
		}
	}
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer srv.Close()
	c := New(srv.URL+"/api/v1/client", "wck_test", "test")
	for _, s := range []string{".", ".."} {
		if _, err := c.FindByExternalRef(context.Background(), s); err == nil {
			t.Errorf("FindByExternalRef(%q): no error", s)
		}
	}
	if hits != 0 {
		t.Errorf("%d request(s) sent for a dot-only ref, want 0", hits)
	}
}

func TestXRColonRefUsesListFilter(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.Path+"?"+r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("external_ref") == "crm:1" {
			_, _ = w.Write([]byte(`{"data":[{"id":17200,"type":"server","status":"active","product_line":"cloud_server"}],"meta":{"total":1,"page":1,"limit":5,"next_page":0}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":[],"meta":{"total":0,"page":1,"limit":5,"next_page":0}}`))
	}))
	defer srv.Close()
	c := New(srv.URL+"/api/v1/client", "wck_test", "test")
	x, err := c.FindByExternalRef(context.Background(), "crm:1")
	if err != nil || x.ServiceID != 17200 || x.Type != "server" || x.ProductLine != "cloud_server" || x.ExternalRef != "crm:1" {
		t.Fatalf("got %+v, %v", x, err)
	}
	if len(seen) != 1 || seen[0] != "/api/v1/client/cloud/services?external_ref=crm%3A1&limit=5" {
		t.Fatalf("requests: %v", seen)
	}
	if _, err := c.FindByExternalRef(context.Background(), "crm:none"); !IsNotFound(err) || !HasCode(err, "external_ref_not_found") {
		t.Fatalf("not found: %v", err)
	}
}
