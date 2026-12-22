package cleaner

import (
	"context"
	"fmt"
	"time"

	"os/exec"
	"strings"
)

type GoCleaner struct{}

func (g *GoCleaner) Name() string {
	return "Go"
}

func (g *GoCleaner) Category() Category {
	return CategoryGo
}

func (g *GoCleaner) Aliases() []string { return nil }

func (g *GoCleaner) IsInstalled(ctx context.Context) bool {
	if _, err := exec.LookPath("go"); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "go", "version").Run(); err != nil {
		return false
	}
	return true
}

// Only target GOCACHE by default; GOMODCACHE is intentionally preserved so
// downloaded modules remain available offline.
func goCacheEnvVars() []string {
	return []string{"GOCACHE"}
}

func goCleanArgs() []string {
	return []string{"clean", "-cache"}
}

func (g *GoCleaner) getCachePaths(ctx context.Context) ([]string, error) {
	var paths []string
	for _, envVar := range goCacheEnvVars() {
		ctxEnv, cancel := context.WithTimeout(ctx, 30*time.Second)
		out, err := exec.CommandContext(ctxEnv, "go", "env", envVar).Output()
		cancel()
		if err == nil {
			if p := strings.TrimSpace(string(out)); p != "" {
				paths = append(paths, p)
			}
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no go cache paths found")
	}
	return paths, nil
}

func (g *GoCleaner) EstimateReclaimable(ctx context.Context) (int64, error) {
	paths, err := g.getCachePaths(ctx)
	if err != nil {
		return 0, err
	}
	return dirsSize(ctx, paths)
}

func (g *GoCleaner) Clean(ctx context.Context, dryRun bool) (int64, error) {
	before, err := g.EstimateReclaimable(ctx)
	if err != nil {
		return 0, err
	}

	if dryRun {
		return before, nil
	}

	ctx2, cancel2 := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel2()
	if err := exec.CommandContext(ctx2, "go", goCleanArgs()...).Run(); err != nil {
		return 0, err
	}

	paths, err := g.getCachePaths(ctx)
	if err != nil {
		return 0, err
	}
	after, err := dirsSize(ctx, paths)
	if err != nil {
		return 0, err
	}
	reclaimed := before - after
	if reclaimed < 0 {
		reclaimed = 0
	}
	return reclaimed, nil
}
