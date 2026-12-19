package tutorial

import (
	"strings"
	"testing"
)

func TestBuildMediaKeySanitizedAndBounded(t *testing.T) {
	key := buildMediaKey("thumbnail", "  Belajar Go / Fiber v3: Sangat Panjang Sekali Namanya 1234567890!  ", ".png")
	if len(key) > 100 {
		t.Fatalf("key exceeds VARCHAR(100): len=%d key=%q", len(key), key)
	}
	if !strings.HasPrefix(key, "thumbnail/thumbnail-") || !strings.HasSuffix(key, ".png") {
		t.Fatalf("unexpected key format: %q", key)
	}
	if strings.ContainsAny(key, " :!") {
		t.Fatalf("key contains unsanitized characters: %q", key)
	}
}
