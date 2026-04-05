// Package payload defines shared JSON types and test data for benchmarking.
package payload

import "encoding/json"

// AIDEV-NOTE: These payloads are used across all framework benchmarks.
// Small (~100 bytes JSON) and Medium (~1KB JSON) payloads test different
// serialization performance characteristics. Pre-marshaled bytes are
// provided so benchmarks don't measure payload construction cost.

// UserSmall is a flat struct producing ~100 bytes of JSON.
// Used to test baseline serialization overhead.
type UserSmall struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Address represents a physical address, used in medium payloads.
type Address struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	State   string `json:"state"`
	ZipCode string `json:"zip_code"`
	Country string `json:"country"`
}

// UserMedium is a nested struct with arrays, producing ~1KB of JSON.
// Tests how frameworks handle more complex serialization/deserialization.
type UserMedium struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Bio       string    `json:"bio"`
	Active    bool      `json:"active"`
	Age       int       `json:"age"`
	Addresses []Address `json:"addresses"`
	Tags      []string  `json:"tags"`
	Scores    []float64 `json:"scores"`
}

// SmallPayload returns a sample UserSmall for GET responses and POST verification.
func SmallPayload() UserSmall {
	return UserSmall{
		ID:    1,
		Name:  "Jane Doe",
		Email: "jane@example.com",
	}
}

// MediumPayload returns a sample UserMedium for GET responses and POST verification.
func MediumPayload() UserMedium {
	return UserMedium{
		ID:     1,
		Name:   "Jane Doe",
		Email:  "jane@example.com",
		Bio:    "Software engineer with 10 years of experience in distributed systems, cloud architecture, and open source development.",
		Active: true,
		Age:    32,
		Addresses: []Address{
			{
				Street:  "123 Main St",
				City:    "San Francisco",
				State:   "CA",
				ZipCode: "94102",
				Country: "US",
			},
			{
				Street:  "456 Oak Ave",
				City:    "Portland",
				State:   "OR",
				ZipCode: "97201",
				Country: "US",
			},
			{
				Street:  "789 Pine Rd",
				City:    "Seattle",
				State:   "WA",
				ZipCode: "98101",
				Country: "US",
			},
		},
		Tags:   []string{"golang", "distributed-systems", "kubernetes", "docker", "postgresql", "kafka", "grpc", "rest-api"},
		Scores: []float64{98.5, 87.3, 95.1, 72.8, 91.0, 88.6, 76.4, 93.2},
	}
}

// SmallJSON returns pre-marshaled JSON bytes for the small payload.
// Used as POST request body in benchmarks to avoid measuring marshal cost.
func SmallJSON() []byte {
	data, err := json.Marshal(SmallPayload())
	if err != nil {
		panic("failed to marshal small payload: " + err.Error())
	}
	return data
}

// MediumJSON returns pre-marshaled JSON bytes for the medium payload.
// Used as POST request body in benchmarks to avoid measuring marshal cost.
func MediumJSON() []byte {
	data, err := json.Marshal(MediumPayload())
	if err != nil {
		panic("failed to marshal medium payload: " + err.Error())
	}
	return data
}
