package client

// GORUNUR TEST — parca t2 (İŞ-20261201-20). Bu dosyayi DEGISTIRME.

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestXRClientT2(t *testing.T) {
	b, _ := json.Marshal(CreateServerRequest{Plan: "eko-2-4", ExternalRef: "crm-1"})
	if !strings.Contains(string(b), `"external_ref":"crm-1"`) {
		t.Fatalf("external_ref gonderilmedi: %s", b)
	}
	b, _ = json.Marshal(CreateServerRequest{Plan: "eko-2-4"})
	if strings.Contains(string(b), "external_ref") {
		t.Fatalf("bos external_ref gonderilmemeli: %s", b)
	}
	var s Server
	if err := json.Unmarshal([]byte(`{"id":5,"external_ref":"crm-1"}`), &s); err != nil || s.ExternalRef == nil || *s.ExternalRef != "crm-1" {
		t.Fatalf("server external_ref: %+v %v", s, err)
	}
	s = Server{}
	if err := json.Unmarshal([]byte(`{"id":5,"external_ref":null}`), &s); err != nil || s.ExternalRef != nil {
		t.Fatalf("server null: %+v %v", s, err)
	}
}
