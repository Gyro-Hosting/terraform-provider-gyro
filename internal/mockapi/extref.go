package mockapi

// Test infrastructure (Mimar, İŞ-20261201-20): GyroAPI 2.48.0 external_ref in the mock API.
//   GET|PUT|DELETE cloud/services/{id}/external_ref, GET cloud/external-refs/{ref},
//   external_ref in POST cloud/servers (409 before the order) and in the server JSON.
// Only servers are services here. Refs are unique per owner and case-sensitive.

import (
	"net/http"
	"regexp"
	"strings"
)

var extRefRe = regexp.MustCompile(`^[A-Za-z0-9._:\-]{1,128}$`)

func (a *API) extRefVal(id int64) any {
	if v, ok := a.extRefs[id]; ok {
		return v
	}
	return nil
}

// extRefOwnerHit returns the service id of owner that holds ref (0 = free).
func (a *API) extRefOwnerHit(owner int64, ref string) int64 {
	for sid, v := range a.extRefs {
		if v == ref {
			if s := a.servers[sid]; s != nil && s.Owner == owner {
				return sid
			}
		}
	}
	return 0
}

// extRefCreateCheck validates body["external_ref"] of a create call. true = an error was written.
func (a *API) extRefCreateCheck(w http.ResponseWriter, owner int64, body map[string]any) bool {
	raw, has := body["external_ref"]
	if !has || raw == nil {
		return false
	}
	ref, isStr := raw.(string)
	if !isStr || !extRefRe.MatchString(ref) {
		fail(w, 422, "invalid_external_ref", "external_ref must be 1-128 characters of A-Z a-z 0-9 . _ : -")
		return true
	}
	if sid := a.extRefOwnerHit(owner, ref); sid > 0 {
		writeJSON(w, 409, map[string]any{"error": map[string]any{"code": "external_ref_exists", "message": "This external_ref is already used by another service.",
			"details": map[string]any{"external_ref": ref, "service_id": sid}}})
		return true
	}
	return false
}

func (a *API) extRefFromBody(id int64, body map[string]any) {
	if a.ExtRefCreateIgnored {
		return
	}
	if ref, _ := body["external_ref"].(string); ref != "" {
		a.extRefs[id] = ref
	}
}

// SetExternalRef sets (ref != "") or clears (ref == "") a ref as if it was changed outside Terraform.
func (a *API) SetExternalRef(id int64, ref string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if ref == "" {
		delete(a.extRefs, id)
		return
	}
	a.extRefs[id] = ref
}

// ExternalRef returns the stored ref of a service ("" = none).
func (a *API) ExternalRef(id int64) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.extRefs[id]
}

// extRefRoute serves the external_ref endpoints. true = handled.
func (a *API) extRefRoute(w http.ResponseWriter, m string, seg []string, owner int64, body map[string]any, id func(int) int64) bool {
	switch {
	case len(seg) == 4 && seg[0] == "cloud" && seg[1] == "services" && seg[3] == "external_ref":
		s := a.servers[id(2)]
		if s == nil || s.Owner != owner {
			fail(w, 404, "service_not_found", "Service not found.")
			return true
		}
		switch m {
		case "GET":
		case "PUT":
			if a.ExtRefPutFails {
				fail(w, 500, "internal_error", "Internal error.")
				return true
			}
			ref, _ := body["external_ref"].(string)
			if !extRefRe.MatchString(ref) {
				fail(w, 422, "invalid_external_ref", "external_ref must be 1-128 characters of A-Z a-z 0-9 . _ : -")
				return true
			}
			if s.Status == "cancelled" {
				fail(w, 422, "invalid_service_state", "The service is cancelled.")
				return true
			}
			if sid := a.extRefOwnerHit(owner, ref); sid > 0 && sid != s.ID {
				writeJSON(w, 409, map[string]any{"error": map[string]any{"code": "external_ref_exists", "message": "This external_ref is already used by another service.",
					"details": map[string]any{"external_ref": ref, "service_id": sid}}})
				return true
			}
			a.extRefs[s.ID] = ref
		case "DELETE":
			delete(a.extRefs, s.ID)
		default:
			fail(w, 405, "method_not_allowed", "Method not allowed.")
			return true
		}
		ok(w, 200, map[string]any{"service_id": s.ID, "external_ref": a.extRefVal(s.ID)}, nil)
		return true
	case len(seg) == 3 && seg[0] == "cloud" && seg[1] == "external-refs" && m == "GET":
		ref := seg[2]
		if strings.Contains(ref, ":") { // live web server: paths with ':' never reach the API (404 HTML page)
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(404)
			_, _ = w.Write([]byte("<html><title>404 Not Found</title></html>"))
			return true
		}
		if !extRefRe.MatchString(ref) {
			fail(w, 422, "invalid_external_ref", "external_ref must be 1-128 characters of A-Z a-z 0-9 . _ : -")
			return true
		}
		if x, ok := a.foreignRefs[ref]; ok && x["owner"] == owner {
			out := map[string]any{}
			for k, v := range x {
				if k != "owner" {
					out[k] = v
				}
			}
			ok2(w, out)
			return true
		}
		sid := a.extRefOwnerHit(owner, ref)
		if sid == 0 {
			fail(w, 404, "external_ref_not_found", "No service has this external_ref.")
			return true
		}
		s := a.servers[sid]
		ok(w, 200, map[string]any{"external_ref": ref, "service_id": sid, "type": "server", "status": s.Status, "product_line": "cloud_server"}, nil)
		return true
	}
	return false
}

func ok2(w http.ResponseWriter, data map[string]any) { ok(w, 200, data, nil) }

// AddForeignExternalRef registers a ref on a non-server service of owner (storage, container, ...) for lookups only.
func (a *API) AddForeignExternalRef(owner int64, ref string, sid int64, typ, line string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.foreignRefs[ref] = map[string]any{"owner": owner, "external_ref": ref, "service_id": sid, "type": typ, "status": "active", "product_line": line}
}

// extRefList serves GET cloud/services?external_ref=<ref> (only this filter; other lists are not mocked). true = handled.
func (a *API) extRefList(w http.ResponseWriter, r *http.Request, m string, seg []string, owner int64) bool {
	ref := r.URL.Query().Get("external_ref")
	if m != "GET" || len(seg) != 2 || seg[0] != "cloud" || seg[1] != "services" || ref == "" {
		return false
	}
	a.ListCalls++
	data := []map[string]any{}
	if x, found := a.foreignRefs[ref]; found && x["owner"] == owner {
		data = append(data, map[string]any{"id": x["service_id"], "type": x["type"], "status": x["status"], "product_line": x["product_line"], "external_ref": ref})
	} else if sid := a.extRefOwnerHit(owner, ref); sid > 0 {
		data = append(data, map[string]any{"id": sid, "type": "server", "status": a.servers[sid].Status, "product_line": "cloud_server", "external_ref": ref})
	}
	ok(w, 200, data, map[string]any{"total": len(data), "page": 1, "limit": 5, "next_page": 0})
	return true
}
