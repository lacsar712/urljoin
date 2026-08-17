package ujoin_test

import (
	"strings"
	"testing"
	"example.com/urljoin/internal/ujoin"
)

func TestKeepScheme(t *testing.T) {
	got := ujoin.JoinURL("https://example.com/api/", "v1/x")
	if !strings.HasPrefix(got, "https://") {
		t.Fatalf("scheme lost: %q", got)
	}
}
