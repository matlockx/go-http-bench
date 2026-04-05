package bench

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	// Import router package to trigger all init() registrations.
	"github.com/matlockx/go-http-bench/router"
)

// AIDEV-NOTE: Benchmark naming convention: Benchmark{Method}_{PayloadSize}/{FrameworkName}
// This allows filtering by method (GET/POST), payload size (Small/Medium), or framework.
//
// For net/http-based frameworks: uses httptest.NewRequest + httptest.NewRecorder
// For native frameworks (Fiber, Hertz): uses their built-in test APIs
//
// All benchmarks use b.ReportAllocs() for memory profiling and b.Loop() (Go 1.24+)
// for automatic warmup and iteration control.

// --- GET benchmarks ---

func BenchmarkGET_Small(b *testing.B) {
	for _, fw := range router.All() {
		b.Run(string(fw.Category)+"/"+fw.Name, func(b *testing.B) {
			b.ReportAllocs()

			if fw.IsNative() {
				benchNativeGET(b, fw, "/small/1")
			} else {
				benchHTTPGET(b, fw, "/small/1")
			}
		})
	}
}

func BenchmarkGET_Medium(b *testing.B) {
	for _, fw := range router.All() {
		b.Run(string(fw.Category)+"/"+fw.Name, func(b *testing.B) {
			b.ReportAllocs()

			if fw.IsNative() {
				benchNativeGET(b, fw, "/medium/1")
			} else {
				benchHTTPGET(b, fw, "/medium/1")
			}
		})
	}
}

// --- POST benchmarks ---

func BenchmarkPOST_Small(b *testing.B) {
	for _, fw := range router.All() {
		b.Run(string(fw.Category)+"/"+fw.Name, func(b *testing.B) {
			b.ReportAllocs()

			if fw.IsNative() {
				benchNativePOST(b, fw, "/small", smallJSON)
			} else {
				benchHTTPPOST(b, fw, "/small", smallJSON)
			}
		})
	}
}

func BenchmarkPOST_Medium(b *testing.B) {
	for _, fw := range router.All() {
		b.Run(string(fw.Category)+"/"+fw.Name, func(b *testing.B) {
			b.ReportAllocs()

			if fw.IsNative() {
				benchNativePOST(b, fw, "/medium", mediumJSON)
			} else {
				benchHTTPPOST(b, fw, "/medium", mediumJSON)
			}
		})
	}
}

// --- net/http benchmark helpers ---

func benchHTTPGET(b *testing.B, fw router.Framework, path string) {
	b.Helper()
	handler := fw.Handler()

	// Verify the handler works before benchmarking.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, newGETRequest(path))
	if rec.Code != http.StatusOK {
		b.Fatalf("%s GET %s returned status %d, want 200", fw.Name, path, rec.Code)
	}

	b.ResetTimer()
	for b.Loop() {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, newGETRequest(path))
	}
}

func benchHTTPPOST(b *testing.B, fw router.Framework, path string, body []byte) {
	b.Helper()
	handler := fw.Handler()

	// Verify the handler works before benchmarking.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, newPOSTRequest(path, body))
	if rec.Code != http.StatusOK {
		b.Fatalf("%s POST %s returned status %d, want 200; body: %s",
			fw.Name, path, rec.Code, rec.Body.String())
	}

	reader := bytes.NewReader(body)
	b.ResetTimer()
	for b.Loop() {
		reader.Reset(body)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, newPOSTRequestWithReader(path, reader))
	}
}

// --- Native framework benchmark helpers (Fiber, Hertz) ---

func benchNativeGET(b *testing.B, fw router.Framework, path string) {
	b.Helper()

	// Verify the native GET works before benchmarking.
	code, _, err := fw.NativeGET(path)
	if err != nil {
		b.Fatalf("%s native GET %s error: %v", fw.Name, path, err)
	}
	if code != http.StatusOK {
		b.Fatalf("%s native GET %s returned status %d, want 200", fw.Name, path, code)
	}

	b.ResetTimer()
	for b.Loop() {
		fw.NativeGET(path)
	}
}

func benchNativePOST(b *testing.B, fw router.Framework, path string, body []byte) {
	b.Helper()

	// Verify the native POST works before benchmarking.
	code, _, err := fw.NativePOST(path, "application/json", body)
	if err != nil {
		b.Fatalf("%s native POST %s error: %v", fw.Name, path, err)
	}
	if code != http.StatusOK {
		b.Fatalf("%s native POST %s returned status %d, want 200", fw.Name, path, code)
	}

	b.ResetTimer()
	for b.Loop() {
		fw.NativePOST(path, "application/json", body)
	}
}
