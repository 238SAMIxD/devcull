package cleaner

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type JetBrainsCleaner struct{}

func (c *JetBrainsCleaner) Name() string       { return "JetBrains" }
func (c *JetBrainsCleaner) Category() Category { return CategoryIDE }

func (c *JetBrainsCleaner) Aliases() []string {
	return []string{"idea", "intellij", "pycharm", "webstorm", "goland", "rider", "clion", "phpstorm", "rubymine"}
}

func jetBrainsPaths(goos, home, localAppData string) []string {
	switch goos {
	case "darwin":
		if home == "" {
			return nil
		}
		return []string{filepath.Join(home, "Library", "Caches", "JetBrains")}
	case "windows":
		if localAppData == "" {
			return nil
		}
		// %LOCALAPPDATA%\JetBrains contains Toolbox\apps (installed IDEs), Fleet data,
		// and local state; restrict strictly to per-IDE <Product>\caches directories.
		root := filepath.Join(localAppData, "JetBrains")
		entries, err := os.ReadDir(root)
		if err != nil {
			return nil
		}
		var paths []string
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			name := entry.Name()
			if strings.EqualFold(name, "Toolbox") || strings.EqualFold(name, "Fleet") {
				continue
			}
			cacheDir := filepath.Join(root, name, "caches")
			if info, err := os.Lstat(cacheDir); err == nil && info.IsDir() {
				paths = append(paths, cacheDir)
			}
		}
		return paths
	default:
		if home == "" {
			return nil
		}
		return []string{filepath.Join(home, ".cache", "JetBrains")}
	}
}

func (c *JetBrainsCleaner) getPaths() []string {
	home, _ := os.UserHomeDir()
	return jetBrainsPaths(runtime.GOOS, home, os.Getenv("LOCALAPPDATA"))
}

func (c *JetBrainsCleaner) IsInstalled(ctx context.Context) bool {
	for _, p := range c.getPaths() {
		if info, err := os.Stat(filepath.Dir(p)); err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

func (c *JetBrainsCleaner) EstimateReclaimable(ctx context.Context) (int64, error) {
	return dirsSize(ctx, c.getPaths())
}

func (c *JetBrainsCleaner) Clean(ctx context.Context, dryRun bool) (int64, error) {
	return cleanDirs(ctx, c.getPaths(), dryRun)
}
