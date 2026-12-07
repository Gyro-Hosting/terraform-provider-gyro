package client

// GORUNUR TEST — parca t3 (İŞ-20261201-20). Bu dosyayi DEGISTIRME.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestXRClientT3(t *testing.T) {
	var got []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		got = append(got, b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(202)
		_, _ = w.Write([]byte(`{"data":{"server":{"id":17300,"status":"inprocess"},"payment":{"method":"balance","status":"paid"}}}`))
	}))
	defer srv.Close()
	c := New(srv.URL+"/api/v1/client", "wck_test", "test")
	if _, err := c.CreateServerFromTemplate(context.Background(), 12, CreateServerRequest{Plan: "standart-2-4", Region: "tr-ist-1", Confirm: true, ExternalRef: "crm-7"}, "k1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.CreateServerFromTemplate(context.Background(), 12, CreateServerRequest{Plan: "standart-2-4", Region: "tr-ist-1", Confirm: true}, "k2"); err != nil {
		t.Fatal(err)
	}
	if got[0]["external_ref"] != "crm-7" {
		t.Fatalf("sablon govdesinde external_ref yok: %v", got[0])
	}
	if _, has := got[1]["external_ref"]; has {
		t.Fatalf("bos external_ref gonderilmemeli: %v", got[1])
	}
}
