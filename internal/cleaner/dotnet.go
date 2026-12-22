package cleaner

import (
	"context"
	"time"

	"os/exec"
	"strings"
)

type DotnetCleaner struct{}

func (d *DotnetCleaner) Name() string {
	return "Dotnet"
}

func (d *DotnetCleaner) Category() Category {
	return CategoryCSharp
}

func (d *DotnetCleaner) Aliases() []string { return nil }

func (d *DotnetCleaner) IsInstalled(ctx context.Context) bool {
	if _, err := exec.LookPath("dotnet"); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "dotnet", "--version").Run(); err != nil {
		return false
	}
	return true
}

// Only target disposable NuGet caches; global-packages is intentionally
// excluded so offline restores and installed package stores remain intact.
var dotnetDisposableCaches = []string{"http-cache", "temp", "plugins-cache"}

func parseDotnetCachePaths(output string) []string {
	var paths []string
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if after, ok := strings.CutPrefix(trimmed, "info :"); ok {
			trimmed = strings.TrimSpace(after)
		}
		for _, cache := range dotnetDisposableCaches {
			if after, ok := strings.CutPrefix(trimmed, cache+":"); ok {
				if path := strings.TrimSpace(after); path != "" {
					paths = append(paths, path)
				}
				break
			}
		}
	}
	return paths
}

func (d *DotnetCleaner) getCachePaths(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "dotnet", "nuget", "locals", "all", "--list").Output()
	if err != nil {
		return nil, err
	}

	return parseDotnetCachePaths(string(out)), nil
}

func (d *DotnetCleaner) EstimateReclaimable(ctx context.Context) (int64, error) {
	paths, err := d.getCachePaths(ctx)
	if err != nil {
		return 0, err
	}
	return dirsSize(ctx, paths)
}

func (d *DotnetCleaner) Clean(ctx context.Context, dryRun bool) (int64, error) {
	before, err := d.EstimateReclaimable(ctx)
	if err != nil {
		return 0, err
	}

	if dryRun || before == 0 {
		return before, nil
	}

	for _, cache := range dotnetDisposableCaches {
		ctx2, cancel2 := context.WithTimeout(ctx, 5*time.Minute)
		err := exec.CommandContext(ctx2, "dotnet", "nuget", "locals", cache, "--clear").Run()
		cancel2()
		if err != nil {
			return 0, err
		}
	}

	afterPaths, err := d.getCachePaths(ctx)
	if err != nil {
		return 0, err
	}
	after, err := dirsSize(ctx, afterPaths)
	if err != nil {
		return 0, err
	}
	reclaimed := before - after
	if reclaimed < 0 {
		reclaimed = 0
	}
	return reclaimed, nil
}
