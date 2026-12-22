package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/238SAMIxD/devcull/internal/cleaner"
	"github.com/238SAMIxD/devcull/internal/engine"
	"github.com/238SAMIxD/devcull/internal/plugin"
	"github.com/238SAMIxD/devcull/internal/stats"
	"github.com/238SAMIxD/devcull/internal/ui"
	"github.com/spf13/cobra"
)

var dryRun bool
var yesRun bool

type runStat struct {
	name      string
	reclaimed int64
}

var cleanCmd = &cobra.Command{
	Use:          "clean [tool...]",
	Short:        "Run the cleaners (optionally specify which tools to clean)",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		allCleaners := getAllCleaners()

		var activeCleaners []cleaner.Cleaner
		if len(args) > 0 {
			for _, c := range allCleaners {
				for _, arg := range args {
					if cleaner.MatchesArg(c, arg) {
						activeCleaners = append(activeCleaners, c)
						break
					}
				}
			}

			if len(activeCleaners) == 0 {
				fmt.Println("No matching tools or categories found for the provided arguments.")
				return nil
			}
		} else {
			activeCleaners = allCleaners
		}

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()

		var nativeTargets []cleaner.Cleaner
		var pluginTargets []cleaner.Cleaner
		for _, c := range activeCleaners {
			if _, isPlugin := c.(*plugin.SubprocessCleaner); isPlugin {
				pluginTargets = append(pluginTargets, c)
			} else {
				nativeTargets = append(nativeTargets, c)
			}
		}

		if !dryRun && !yesRun {
			incScan, stopSpinner := ui.StartProgressSpinner(ctx, "Scanning pre-flight...", len(nativeTargets)+len(pluginTargets))
			scanResults := engine.Scan(ctx, nativeTargets, incScan)
			if ctx.Err() == nil && len(pluginTargets) > 0 {
				scanResults = append(scanResults, engine.ScanPlugins(ctx, pluginTargets, incScan)...)
			}
			stopSpinner()

			totalReclaimable, warnings, err := summarizePreflight(ctx, scanResults)
			for _, w := range warnings {
				fmt.Println(w)
			}
			if err != nil {
				return err
			}

			if totalReclaimable == 0 {
				fmt.Println("Nothing to clean.")
				return nil
			}

			fmt.Printf("Are you sure you want to reclaim %s? [y/N] ", ui.FormatBytes(totalReclaimable))
			reader := bufio.NewReader(os.Stdin)
			resp, _ := reader.ReadString('\n')
			resp = strings.ToLower(strings.TrimSpace(resp))
			if resp != "y" && resp != "yes" {
				fmt.Println("Aborted.")
				return nil
			}
		}

		var sessionTotal int64
		var hasError bool
		var successfulRuns []runStat

		if len(nativeTargets) > 0 {
			fmt.Println("\n--- Standard cleaners ---")
		}

		incNative, stopNativeSpinner := ui.StartProgressSpinner(ctx, "Cleaning standard targets...", len(nativeTargets))
		nativeStart := time.Now()
		nativeResults := engine.Run(ctx, nativeTargets, dryRun, incNative)
		nativeDuration := time.Since(nativeStart)
		stopNativeSpinner()

		nTotal, nHasErr, nRuns := printCleanResults(nativeResults, args, dryRun)
		fmt.Printf("\nStandard cleaners completed in %s. Subtotal: %s\n", nativeDuration.Round(time.Millisecond), ui.FormatBytes(nTotal))
		sessionTotal += nTotal
		if nHasErr {
			hasError = true
		}
		successfulRuns = append(successfulRuns, nRuns...)

		var pluginsDuration time.Duration

		if ctx.Err() == nil && len(pluginTargets) > 0 {
			fmt.Println("\n--- Plugins ---")
			incPlugin, stopPluginSpinner := ui.StartProgressSpinner(ctx, "Cleaning plugins...", len(pluginTargets))
			pluginsStart := time.Now()

			pluginResults := engine.RunPlugins(ctx, pluginTargets, dryRun, incPlugin)

			pluginsDuration = time.Since(pluginsStart)
			stopPluginSpinner()

			pTotal, pHasErr, pRuns := printCleanResults(pluginResults, args, dryRun)
			fmt.Printf("\nPlugins completed in %s. Subtotal: %s\n", pluginsDuration.Round(time.Millisecond), ui.FormatBytes(pTotal))
			sessionTotal += pTotal
			if pHasErr {
				hasError = true
			}
			successfulRuns = append(successfulRuns, pRuns...)
		}

		if dryRun {
			fmt.Printf("\n🎉 Total space you COULD reclaim: %s\n", ui.FormatBytes(sessionTotal))
		} else {
			fmt.Printf("\n🎉 Total space reclaimed this session: %s\n", ui.FormatBytes(sessionTotal))
			if sessionTotal > 0 {
				state, err := stats.LoadAndLock()
				if err != nil {
					fmt.Printf("⚠️ Failed to load stats for saving: %v\n", err)
					hasError = true
				} else {
					defer state.Unlock()
					for _, run := range successfulRuns {
						state.AddRun(run.name, run.reclaimed)
					}
					if err := state.Save(); err != nil {
						fmt.Printf("⚠️ Failed to save stats: %v\n", err)
						hasError = true
					}
				}
			}
		}

		fmt.Printf("⏱️ Total Time: %s\n", (nativeDuration + pluginsDuration).Round(time.Millisecond))

		if hasError {
			return fmt.Errorf("completed with errors")
		}

		return nil
	},
}

func summarizePreflight(ctx context.Context, results []engine.ScanResult) (int64, []string, error) {
	if ctx.Err() != nil {
		return 0, nil, ctx.Err()
	}

	var totalReclaimable int64
	var warnings []string
	hadScanErr := false
	for _, r := range results {
		if r.Err != nil {
			if errors.Is(r.Err, context.Canceled) {
				continue
			}
			hadScanErr = true
			warnings = append(warnings, fmt.Sprintf("⚠️ %s scan failed: %v", r.CleanerName, r.Err))
			continue
		}
		if !r.Skipped {
			totalReclaimable += r.Reclaimable
		}
	}

	if totalReclaimable == 0 && hadScanErr {
		return 0, warnings, fmt.Errorf("preflight scan failed")
	}
	return totalReclaimable, warnings, nil
}

func printCleanResults(results []engine.Result, args []string, dryRun bool) (int64, bool, []runStat) {
	var total int64
	var hasError bool
	var successfulRuns []runStat
	hasArgs := len(args) > 0

	for _, r := range results {
		if r.Skipped {
			if hasArgs {
				fmt.Printf("⏭️  %s skipped (not installed)\n", r.CleanerName)
			}
			continue
		}
		if r.Reclaimed > 0 {
			total += r.Reclaimed
			if !dryRun && r.Err != nil {
				successfulRuns = append(successfulRuns, runStat{name: r.CleanerName, reclaimed: r.Reclaimed})
			}
		}

		if r.Err != nil {
			fmt.Printf("❌ %s failed: %v\n", r.CleanerName, r.Err)
			if r.Reclaimed > 0 {
				if dryRun {
					fmt.Printf("   (Partially would reclaim %s)\n", ui.FormatBytes(r.Reclaimed))
				} else {
					fmt.Printf("   (Partially reclaimed %s)\n", ui.FormatBytes(r.Reclaimed))
				}
			}
			hasError = true
			continue
		}

		if r.Reclaimed > 0 {
			if dryRun {
				fmt.Printf("[DRY RUN] %s would reclaim %s\n", r.CleanerName, ui.FormatBytes(r.Reclaimed))
			} else {
				fmt.Printf("✅ %s reclaimed %s\n", r.CleanerName, ui.FormatBytes(r.Reclaimed))
				successfulRuns = append(successfulRuns, runStat{name: r.CleanerName, reclaimed: r.Reclaimed})
			}
		}
	}
	return total, hasError, successfulRuns
}

func init() {
	cleanCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simulate cleanup without deleting files")
	cleanCmd.Flags().BoolVarP(&yesRun, "yes", "y", false, "Skip confirmation prompt")
	rootCmd.AddCommand(cleanCmd)
}
