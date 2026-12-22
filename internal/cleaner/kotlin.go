package cleaner

import (
	"context"

	"os"
	"path/filepath"
)

type KotlinCleaner struct{}

func (k *KotlinCleaner) Name() string       { return "Kotlin" }
func (k *KotlinCleaner) Category() Category { return CategoryJava }

func (k *KotlinCleaner) Aliases() []string { return nil }

func (k *KotlinCleaner) getCachePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	// Only clear the disposable cache subdirectory; ~/.konan also holds
	// Kotlin/Native compiler toolchains and platform SDKs.
	return filepath.Join(home, ".konan", "cache"), nil
}

func (k *KotlinCleaner) IsInstalled(ctx context.Context) bool {
	p, err := k.getCachePath()
	if err != nil {
		return false
	}
	info, err := os.Stat(filepath.Dir(p))
	return err == nil && info.IsDir()
}

func (k *KotlinCleaner) EstimateReclaimable(ctx context.Context) (int64, error) {
	p, err := k.getCachePath()
	if err != nil {
		return 0, err
	}
	return dirSize(ctx, p)
}

func (k *KotlinCleaner) Clean(ctx context.Context, dryRun bool) (int64, error) {
	p, err := k.getCachePath()
	if err != nil {
		return 0, err
	}
	return cleanDirs(ctx, []string{p}, dryRun)
}
