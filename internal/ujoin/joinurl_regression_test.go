package ujoin_test

import (
	"net/url"
	"testing"

	"example.com/urljoin/internal/ujoin"
)

// TestJoinURLRegression guards against the original bug where path.Join
// collapsed the "://" separator into ":/", dropping the scheme.
func TestJoinURLRegression(t *testing.T) {
	cases := []struct {
		name string
		base string
		ref  string
		want string
	}{
		{"relative ref keeps scheme", "https://example.com/api/", "v1/x", "https://example.com/api/v1/x"},
		{"no trailing slash on base", "https://example.com/api", "v1/x", "https://example.com/api/v1/x"},
		{"leading slash ref still concatenates", "https://example.com/api/", "/v1/x", "https://example.com/api/v1/x"},
		{"absolute ref url wins", "https://example.com/api/", "https://other.com/x", "https://other.com/x"},
		{"http scheme preserved", "http://example.com/a/", "b", "http://example.com/a/b"},
		{"root base", "https://example.com/", "a/b", "https://example.com/a/b"},
		{"empty base path", "https://example.com", "a/b", "https://example.com/a/b"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ujoin.JoinURL(c.base, c.ref)
			if got != c.want {
				t.Fatalf("JoinURL(%q, %q) = %q, want %q", c.base, c.ref, got, c.want)
			}
			// The result must remain a valid URL that keeps its scheme.
			u, err := url.Parse(got)
			if err != nil {
				t.Fatalf("result not a valid URL: %q: %v", got, err)
			}
			if u.Scheme == "" {
				t.Fatalf("result lost its scheme: %q", got)
			}
		})
	}
}
