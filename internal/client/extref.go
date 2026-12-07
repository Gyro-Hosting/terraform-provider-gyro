package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// GyroAPI 2.48.0: your own unique reference (external_ref) on a service.

// ExternalRefPattern is the allowed form of an external_ref: 1-128 characters of A-Z a-z 0-9 . _ : -
var ExternalRefPattern = regexp.MustCompile(`^[A-Za-z0-9._:\-]{1,128}$`)

// ValidExternalRef reports whether s is an allowed external_ref. "." and ".." are refused: in a URL path
// (GET cloud/external-refs/{ref}) they are dot segments and would address another endpoint.
func ValidExternalRef(s string) bool {
	return s != "." && s != ".." && ExternalRefPattern.MatchString(s)
}

// ServiceExternalRef is the answer of GET|PUT|DELETE cloud/services/{id}/external_ref.
type ServiceExternalRef struct {
	ServiceID   int64   `json:"service_id"`
	ExternalRef *string `json:"external_ref"`
}

// ExternalRefMatch is the answer of GET cloud/external-refs/{ref}.
type ExternalRefMatch struct {
	ExternalRef string `json:"external_ref"`
	ServiceID   int64  `json:"service_id"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	ProductLine string `json:"product_line"`
}

// ServiceExternalRef reads the external_ref of a service (ExternalRef nil = none).
func (c *Client) ServiceExternalRef(ctx context.Context, serviceID int64) (*ServiceExternalRef, error) {
	var r ServiceExternalRef
	_, err := c.Do(ctx, http.MethodGet, fmt.Sprintf("cloud/services/%d/external_ref", serviceID), nil, nil, "", &r)
	return &r, err
}

// SetServiceExternalRef sets or changes the external_ref of a service (409 external_ref_exists when used).
func (c *Client) SetServiceExternalRef(ctx context.Context, serviceID int64, ref string) (*ServiceExternalRef, error) {
	var r ServiceExternalRef
	_, err := c.Do(ctx, http.MethodPut, fmt.Sprintf("cloud/services/%d/external_ref", serviceID), nil, map[string]any{"external_ref": ref}, "", &r)
	return &r, err
}

// DeleteServiceExternalRef removes the external_ref of a service (the reference is free again).
func (c *Client) DeleteServiceExternalRef(ctx context.Context, serviceID int64) error {
	_, err := c.Do(ctx, http.MethodDelete, fmt.Sprintf("cloud/services/%d/external_ref", serviceID), nil, nil, "", nil)
	return err
}

// FindByExternalRef finds the service that has exactly this external_ref (404 external_ref_not_found).
func (c *Client) FindByExternalRef(ctx context.Context, ref string) (*ExternalRefMatch, error) {
	if !ValidExternalRef(ref) {
		return nil, fmt.Errorf("%q is not a valid external_ref (1-128 characters of A-Z a-z 0-9 . _ : -, not . or ..)", ref)
	}
	if strings.Contains(ref, ":") {
		return c.findByExternalRefList(ctx, ref)
	}
	var r ExternalRefMatch
	_, err := c.Do(ctx, http.MethodGet, fmt.Sprintf("cloud/external-refs/%s", url.PathEscape(ref)), nil, nil, "", &r)
	return &r, err
}

// findByExternalRefList looks a ref up with the list filter GET cloud/services?external_ref= (same owner and
// permission checks). Used for refs with ':': the web server in front of the API routes only paths of
// [0-9a-zA-Z-_/.], so cloud/external-refs/a:b never reaches the API (404 page, checked on the live API 07.12.2026).
func (c *Client) findByExternalRefList(ctx context.Context, ref string) (*ExternalRefMatch, error) {
	var list []Service
	if _, err := c.Do(ctx, http.MethodGet, "cloud/services", url.Values{"external_ref": {ref}, "limit": {"5"}}, nil, "", &list); err != nil {
		return nil, err
	}
	for _, s := range list {
		if s.ID > 0 {
			return &ExternalRefMatch{ExternalRef: ref, ServiceID: s.ID, Type: s.Type, Status: s.Status, ProductLine: s.ProductLine}, nil
		}
	}
	return nil, &APIError{Status: http.StatusNotFound, Code: "external_ref_not_found", Message: "No service with this external_ref."}
}
