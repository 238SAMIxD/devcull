package cleaner

import (
	"context"

	"os"
	"path/filepath"
	"runtime"
)

type UnityCleaner struct{}

func (u *UnityCleaner) Name() string       { return "Unity" }
func (u *UnityCleaner) Category() Category { return CategoryCSharp }

func (u *UnityCleaner) Aliases() []string { return nil }

func unityCachePaths(goos, home, localAppData, configDir string) []string {
	// UnityHub/Downloads holds multi-GB Unity Editor installers and is
	// intentionally excluded across all platforms.
	switch goos {
	case "darwin":
		if home == "" {
			return nil
		}
		return []string{
			filepath.Join(home, "Library", "Unity", "cache", "packages"),
			filepath.Join(home, "Library", "Caches", "Unity", "gi_cache"),
		}
	case "windows":
		if localAppData == "" {
			return nil
		}
		return []string{
			filepath.Join(localAppData, "Unity", "cache", "packages"),
			filepath.Join(localAppData, "Unity", "cache", "gi_cache"),
		}
	default:
		if configDir == "" {
			return nil
		}
		return []string{
			filepath.Join(configDir, "unity3d", "cache", "packages"),
			filepath.Join(configDir, "unity3d", "cache", "gi_cache"),
		}
	}
}

func (u *UnityCleaner) getCachePaths() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	var localAppData string
	if runtime.GOOS == "windows" {
		localAppData = os.Getenv("LOCALAPPDATA")
		if localAppData != "" && !filepath.IsAbs(localAppData) {
			if abs, err := filepath.Abs(localAppData); err == nil {
				localAppData = abs
			} else {
				localAppData = ""
			}
		}
	}

	var configDir string
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
		configDir, err = os.UserConfigDir()
		if err != nil {
			return nil
		}
	}

	return unityCachePaths(runtime.GOOS, home, localAppData, configDir)
}

func (u *UnityCleaner) IsInstalled(ctx context.Context) bool {
	for _, p := range u.getCachePaths() {
		if info, err := os.Stat(filepath.Dir(p)); err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

func (u *UnityCleaner) EstimateReclaimable(ctx context.Context) (int64, error) {
	return dirsSize(ctx, u.getCachePaths())
}

func (u *UnityCleaner) Clean(ctx context.Context, dryRun bool) (int64, error) {
	return cleanDirs(ctx, u.getCachePaths(), dryRun)
}
