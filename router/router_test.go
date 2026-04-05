package router_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/matlockx/go-http-bench/payload"
	"github.com/matlockx/go-http-bench/router"
)

// AIDEV-NOTE: Correctness tests verify every registered framework returns valid
// JSON with HTTP 200 for all four route combinations. These are NOT benchmarks;
// they ensure the adapters work correctly before trusting performance numbers.
//
// Both http.Handler-based and native (Fiber, Hertz) frameworks are tested
// through a unified table-driven approach.

func TestAllFrameworks_GET_Small(t *testing.T) {
	t.Parallel()
	expected := payload.SmallPayload()

	for _, fw := range router.All() {
		t.Run(fw.Name, func(t *testing.T) {
			t.Parallel()
			code, body := doGET(t, fw, "/small/1")
			assertStatus(t, code, http.StatusOK)

			var got payload.UserSmall
			mustUnmarshal(t, body, &got)
			if got != expected {
				t.Errorf("body mismatch:\n  got:  %+v\n  want: %+v", got, expected)
			}
		})
	}
}

func TestAllFrameworks_GET_Medium(t *testing.T) {
	t.Parallel()
	expected := payload.MediumPayload()

	for _, fw := range router.All() {
		t.Run(fw.Name, func(t *testing.T) {
			t.Parallel()
			code, body := doGET(t, fw, "/medium/1")
			assertStatus(t, code, http.StatusOK)

			var got payload.UserMedium
			mustUnmarshal(t, body, &got)
			if !reflect.DeepEqual(got, expected) {
				t.Errorf("body mismatch:\n  got:  %+v\n  want: %+v", got, expected)
			}
		})
	}
}

func TestAllFrameworks_POST_Small(t *testing.T) {
	t.Parallel()
	input := payload.SmallPayload()
	inputJSON := payload.SmallJSON()

	for _, fw := range router.All() {
		t.Run(fw.Name, func(t *testing.T) {
			t.Parallel()
			code, body := doPOST(t, fw, "/small", inputJSON)
			assertStatus(t, code, http.StatusOK)

			var got payload.UserSmall
			mustUnmarshal(t, body, &got)
			if got != input {
				t.Errorf("round-trip mismatch:\n  got:  %+v\n  want: %+v", got, input)
			}
		})
	}
}

func TestAllFrameworks_POST_Medium(t *testing.T) {
	t.Parallel()
	input := payload.MediumPayload()
	inputJSON := payload.MediumJSON()

	for _, fw := range router.All() {
		t.Run(fw.Name, func(t *testing.T) {
			t.Parallel()
			code, body := doPOST(t, fw, "/medium", inputJSON)
			assertStatus(t, code, http.StatusOK)

			var got payload.UserMedium
			mustUnmarshal(t, body, &got)
			if !reflect.DeepEqual(got, input) {
				t.Errorf("round-trip mismatch:\n  got:  %+v\n  want: %+v", got, input)
			}
		})
	}
}

func TestRegistryNotEmpty(t *testing.T) {
	t.Parallel()
	all := router.All()
	if len(all) == 0 {
		t.Fatal("no frameworks registered; init() functions may not have run")
	}
	t.Logf("registered %d frameworks:", len(all))
	for _, fw := range all {
		t.Logf("  - %s (%s)", fw.Name, fw.Category)
	}
}

func TestByCategory(t *testing.T) {
	t.Parallel()
	routers := router.ByCategory(router.CategoryRouter)
	frameworks := router.ByCategory(router.CategoryFramework)

	if len(routers) == 0 {
		t.Error("expected at least one router-category framework")
	}
	if len(frameworks) == 0 {
		t.Error("expected at least one framework-category framework")
	}

	total := len(routers) + len(frameworks)
	if total != len(router.All()) {
		t.Errorf("category split %d + %d = %d, want %d",
			len(routers), len(frameworks), total, len(router.All()))
	}
}

func TestIsNative(t *testing.T) {
	t.Parallel()
	for _, fw := range router.All() {
		t.Run(fw.Name, func(t *testing.T) {
			if fw.IsNative() {
				if fw.Handler != nil {
					t.Error("native framework should have nil Handler")
				}
				if fw.NativeGET == nil {
					t.Error("native framework should have non-nil NativeGET")
				}
				if fw.NativePOST == nil {
					t.Error("native framework should have non-nil NativePOST")
				}
			} else {
				if fw.Handler == nil {
					t.Error("non-native framework should have non-nil Handler")
				}
			}
		})
	}
}

// --- Test helpers ---

// doGET issues a GET request against the framework and returns status + body.
func doGET(t *testing.T, fw router.Framework, path string) (int, []byte) {
	t.Helper()
	if fw.IsNative() {
		code, body, err := fw.NativeGET(path)
		if err != nil {
			t.Fatalf("native GET %s failed: %v", path, err)
		}
		return code, body
	}

	h := fw.Handler()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code, w.Body.Bytes()
}

// doPOST issues a POST request with a JSON body and returns status + body.
func doPOST(t *testing.T, fw router.Framework, path string, jsonBody []byte) (int, []byte) {
	t.Helper()
	if fw.IsNative() {
		code, body, err := fw.NativePOST(path, "application/json", jsonBody)
		if err != nil {
			t.Fatalf("native POST %s failed: %v", path, err)
		}
		return code, body
	}

	h := fw.Handler()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code, w.Body.Bytes()
}

// assertStatus fails if the HTTP status code doesn't match expected.
func assertStatus(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("status = %d, want %d", got, want)
	}
}

// mustUnmarshal decodes JSON or fails the test.
func mustUnmarshal(t *testing.T, data []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("failed to unmarshal response: %v\nbody: %s", err, data)
	}
}
