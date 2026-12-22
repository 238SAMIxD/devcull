package cleaner

import (
	"context"
	"strings"
	"testing"
)

func TestBrewCacheHelpers_RejectUnsafePath(t *testing.T) {
	ctx := context.Background()
	const unsafe = "/"
	const wantPrefix = "homebrew cache path rejected by safety guard:"

	if _, err := brewCacheSize(ctx, unsafe); err == nil || !strings.HasPrefix(err.Error(), wantPrefix) {
		t.Errorf("brewCacheSize(%q) error = %v, want prefix %q", unsafe, err, wantPrefix)
	}
	if _, err := brewCleanCache(ctx, unsafe, false); err == nil || !strings.HasPrefix(err.Error(), wantPrefix) {
		t.Errorf("brewCleanCache(%q, false) error = %v, want prefix %q", unsafe, err, wantPrefix)
	}
	if _, err := brewCleanCache(ctx, unsafe, true); err == nil || !strings.HasPrefix(err.Error(), wantPrefix) {
		t.Errorf("brewCleanCache(%q, true) error = %v, want prefix %q", unsafe, err, wantPrefix)
	}
}
