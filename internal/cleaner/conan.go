package cleaner

import (
	"context"

	"os"
	"path/filepath"
)

// ConanCleaner is intentionally excluded from Native() and returns no paths.
// ~/.conan/data (Conan 1) and ~/.conan2/p (Conan 2) are the entire package
// stores (exported recipes, locally built/private packages, and Conan 2's
// SQLite index), not strictly disposable download caches. Conan does not
// expose a default disposable download cache subdirectory; users configure
// storage.download_cache / core.download:download_cache explicitly or run
// `conan cache clean` / `conan remove` directly.
type ConanCleaner struct{}

func (c *ConanCleaner) Name() string       { return "Conan" }
func (c *ConanCleaner) Category() Category { return CategoryCpp }

func (c *ConanCleaner) Aliases() []string { return nil }

func (c *ConanCleaner) getCachePaths() []string {
	return nil
}

func (c *ConanCleaner) IsInstalled(ctx context.Context) bool {
	for _, p := range c.getCachePaths() {
		if info, err := os.Stat(filepath.Dir(p)); err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

func (c *ConanCleaner) EstimateReclaimable(ctx context.Context) (int64, error) {
	return dirsSize(ctx, c.getCachePaths())
}

func (c *ConanCleaner) Clean(ctx context.Context, dryRun bool) (int64, error) {
	return cleanDirs(ctx, c.getCachePaths(), dryRun)
}
