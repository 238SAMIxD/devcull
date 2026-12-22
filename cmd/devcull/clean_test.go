package main

import (
	"context"
	"errors"
	"testing"

	"github.com/238SAMIxD/devcull/internal/engine"
)

func TestPrintCleanResults(t *testing.T) {
	results := []engine.Result{
		{CleanerName: "Node", Reclaimed: 1024, Skipped: false, Err: nil},
		{CleanerName: "FailTool", Reclaimed: 0, Skipped: false, Err: errors.New("some error")},
		{CleanerName: "SkippedTool", Reclaimed: 0, Skipped: true, Err: nil},
		{CleanerName: "PartialFail", Reclaimed: 512, Skipped: false, Err: errors.New("partial")},
	}

	total, hasErr, successfulRuns := printCleanResults(results, []string{}, false)

	if total != 1536 {
		t.Errorf("Expected total 1536, got %d", total)
	}
	if !hasErr {
		t.Error("Expected hasErr to be true")
	}
	if len(successfulRuns) != 2 {
		t.Errorf("Expected 2 successful runs, got %d", len(successfulRuns))
	}

	totalDry, hasErrDry, successfulRunsDry := printCleanResults(results, []string{}, true)
	if totalDry != 1536 {
		t.Errorf("Expected dry total 1536, got %d", totalDry)
	}
	if !hasErrDry {
		t.Error("Expected dry hasErr to be true")
	}
	if len(successfulRunsDry) != 0 {
		t.Errorf("Expected 0 successful runs in dry run, got %d", len(successfulRunsDry))
	}
}

func TestSummarizePreflight(t *testing.T) {
	t.Run("canceled context with no results returns canceled without warnings", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		results := []engine.ScanResult{
			{CleanerName: "Homebrew", Err: context.Canceled},
		}
		total, warnings, err := summarizePreflight(ctx, results)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
		if total != 0 {
			t.Errorf("expected total 0, got %d", total)
		}
		if len(warnings) != 0 {
			t.Errorf("expected no warnings on cancel, got %v", warnings)
		}
	})

	t.Run("canceled context with partial results still aborts", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		results := []engine.ScanResult{
			{CleanerName: "Node", Reclaimable: 2048},
			{CleanerName: "Homebrew", Err: context.Canceled},
		}
		total, warnings, err := summarizePreflight(ctx, results)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
		if total != 0 {
			t.Errorf("expected total 0, got %d", total)
		}
		if len(warnings) != 0 {
			t.Errorf("expected no warnings on cancel, got %v", warnings)
		}
	})

	t.Run("all non-skipped cleaners failing returns error", func(t *testing.T) {
		results := []engine.ScanResult{
			{CleanerName: "Homebrew", Err: errors.New("homebrew cache path rejected by safety guard: /tmp")},
			{CleanerName: "SkippedTool", Skipped: true},
		}
		total, warnings, err := summarizePreflight(context.Background(), results)
		if err == nil {
			t.Fatalf("expected error when all non-skipped cleaners fail")
		}
		if total != 0 {
			t.Errorf("expected total 0, got %d", total)
		}
		if len(warnings) != 1 {
			t.Errorf("expected 1 warning, got %v", warnings)
		}
	})

	t.Run("partial failure keeps reclaimable total and returns warning", func(t *testing.T) {
		results := []engine.ScanResult{
			{CleanerName: "Homebrew", Err: errors.New("safety guard")},
			{CleanerName: "Cargo", Reclaimable: 4096},
			{CleanerName: "CanceledTool", Err: context.Canceled},
		}
		total, warnings, err := summarizePreflight(context.Background(), results)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if total != 4096 {
			t.Errorf("expected total 4096, got %d", total)
		}
		if len(warnings) != 1 {
			t.Errorf("expected 1 warning, got %v", warnings)
		}
	})

	t.Run("no errors and nothing reclaimable succeeds with zero", func(t *testing.T) {
		results := []engine.ScanResult{
			{CleanerName: "Cargo", Reclaimable: 0},
			{CleanerName: "SkippedTool", Skipped: true},
		}
		total, warnings, err := summarizePreflight(context.Background(), results)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if total != 0 || len(warnings) != 0 {
			t.Errorf("expected 0 and no warnings, got total=%d warnings=%v", total, warnings)
		}
	})

	t.Run("cleanCmd silences usage output on runtime errors", func(t *testing.T) {
		if !cleanCmd.SilenceUsage {
			t.Errorf("expected cleanCmd.SilenceUsage to be true")
		}
	})
}
