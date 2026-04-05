// Package bench provides the benchmark harness for HTTP framework comparison.
package bench

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/matlockx/go-http-bench/payload"
)

// AIDEV-NOTE: Pre-marshaled payloads are created once and reused across all
// benchmark iterations. Request bodies use bytes.NewReader for zero-copy
// reuse (Reset is called each iteration instead of allocating a new reader).

var (
	// Pre-marshaled JSON payloads for POST request bodies.
	smallJSON  = payload.SmallJSON()
	mediumJSON = payload.MediumJSON()
)

// newGETRequest creates an HTTP GET request for the given path.
func newGETRequest(path string) *http.Request {
	return httptest.NewRequest(http.MethodGet, path, nil)
}

// newPOSTRequest creates an HTTP POST request with the given JSON body.
// Used only in verification steps (not the benchmark loop itself).
func newPOSTRequest(path string, body []byte) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

// newPOSTRequestWithReader creates an HTTP POST request using an existing reader.
// The caller is responsible for resetting the reader between iterations.
func newPOSTRequestWithReader(path string, reader io.Reader) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, reader)
	req.Header.Set("Content-Type", "application/json")
	return req
}
