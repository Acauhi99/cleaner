package cleanup

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"cleaner/internal/analysis"

	container "github.com/docker/docker/api/types/container"
	image "github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
)

func Interactive(ctx context.Context, cli *client.Client, opts *analysis.CleanOptions) *analysis.CleanupSummary {
	start := time.Now()
	summary := &analysis.CleanupSummary{}

	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("INTERACTIVE CLEANUP MODE")
	if opts.DryRun {
		fmt.Println("[DRY RUN - No changes will be made]")
	}
	fmt.Println(strings.Repeat("=", 50))

	cleanDanglingImages(ctx, cli, opts, summary)
	cleanStoppedContainers(ctx, cli, opts, summary)
	cleanUnusedNetworks(ctx, cli, opts, summary)
	cleanUnusedVolumes(ctx, cli, opts, summary)

	summary.Duration = time.Since(start).Seconds()

	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("CLEANUP SUMMARY")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("Containers removed: %d\n", summary.ContainersRemoved)
	fmt.Printf("Images removed: %d (%.2f GB freed)\n", summary.ImagesRemoved, toGB(summary.SpaceFreed))
	fmt.Printf("Volumes removed: %d\n", summary.VolumesRemoved)
	fmt.Printf("Networks removed: %d\n", summary.NetworksRemoved)
	fmt.Printf("Total space freed: %.2f GB\n", toGB(summary.SpaceFreed))
	fmt.Printf("Time taken: %.2fs\n", summary.Duration)

	return summary
}

func cleanDanglingImages(ctx context.Context, cli *client.Client, opts *analysis.CleanOptions, summary *analysis.CleanupSummary) {
	fmt.Println("\n[1/4] Dangling Images")

	danglingList := analysis.ListDanglingImagesFiltered(ctx, cli, opts)
	if len(danglingList) == 0 {
		fmt.Println("  No dangling images found")
		return
	}

	var totalSize int64
	for _, img := range danglingList {
		totalSize += img.Size
	}

	fmt.Printf("  Found: %d dangling images (%.2f GB)\n", len(danglingList), toGB(totalSize))
	fmt.Println("  Risk Level: LOW - Safe to remove")

	if opts.OlderThan > 0 {
		fmt.Printf("  Filtered by age: older than %v\n", opts.OlderThan)
	}

	if !opts.AutoConfirm && !confirm("  Remove dangling images?") {
		fmt.Println("  Skipped")
		return
	}

	if opts.DryRun {
		fmt.Printf("  [DRY RUN] Would remove: %d images, would free %.2f GB\n", len(danglingList), toGB(totalSize))
		return
	}

	analysis.Logger.Info("Removing dangling images", "count", len(danglingList), "size_gb", toGB(totalSize))

	removed := 0
	var savedSpace int64
	for _, img := range danglingList {
		if _, err := cli.ImageRemove(ctx, img.ID, image.RemoveOptions{Force: false}); err == nil {
			removed++
			savedSpace += img.Size
		} else {
			analysis.Logger.Warn("Failed to remove image", "id", img.ID[:12], "error", err)
		}
	}

	summary.ImagesRemoved = removed
	summary.SpaceFreed += savedSpace

	fmt.Printf("  ✓ Removed: %d images, freed %.2f GB\n", removed, toGB(savedSpace))
}

func cleanStoppedContainers(ctx context.Context, cli *client.Client, opts *analysis.CleanOptions, summary *analysis.CleanupSummary) {
	fmt.Println("\n[2/4] Stopped Containers")

	stoppedList := analysis.ListStoppedContainersFiltered(ctx, cli, opts)
	if len(stoppedList) == 0 {
		fmt.Println("  No stopped containers found")
		return
	}

	fmt.Printf("  Found: %d stopped containers\n", len(stoppedList))
	fmt.Println("  Risk Level: MEDIUM - May contain logs/data")

	fmt.Println("\n  Containers to remove:")
	for i, c := range stoppedList {
		name := "unnamed"
		if len(c.Names) > 0 {
			name = strings.TrimPrefix(c.Names[0], "/")
		}
		fmt.Printf("    %d. %s (ID: %.12s, Status: %s)\n", i+1, name, c.ID, c.Status)
		if i >= 9 {
			fmt.Printf("    ... and %d more\n", len(stoppedList)-10)
			break
		}
	}

	if opts.OlderThan > 0 {
		fmt.Printf("  Filtered by age: older than %v\n", opts.OlderThan)
	}
	if len(opts.ExcludeList) > 0 {
		fmt.Printf("  Excluded patterns: %v\n", opts.ExcludeList)
	}

	if !opts.AutoConfirm && !confirm("\n  Remove these containers?") {
		fmt.Println("  Skipped")
		return
	}

	if opts.DryRun {
		fmt.Printf("  [DRY RUN] Would remove: %d containers\n", len(stoppedList))
		return
	}

	analysis.Logger.Info("Removing stopped containers", "count", len(stoppedList))

	removed := 0
	for _, c := range stoppedList {
		if err := cli.ContainerRemove(ctx, c.ID, container.RemoveOptions{}); err == nil {
			removed++
		} else {
			analysis.Logger.Warn("Failed to remove container", "id", c.ID[:12], "error", err)
		}
	}

	summary.ContainersRemoved = removed

	fmt.Printf("  ✓ Removed: %d containers\n", removed)
}

func cleanUnusedNetworks(ctx context.Context, cli *client.Client, opts *analysis.CleanOptions, summary *analysis.CleanupSummary) {
	fmt.Println("\n[3/4] Unused Networks")

	unusedList := analysis.ListUnusedNetworksFiltered(ctx, cli, opts)
	if len(unusedList) == 0 {
		fmt.Println("  No unused custom networks found")
		return
	}

	fmt.Printf("  Found: %d unused custom networks\n", len(unusedList))
	fmt.Println("  Risk Level: LOW - Safe to remove")

	fmt.Println("\n  Networks to remove:")
	for i, net := range unusedList {
		fmt.Printf("    %d. %s (ID: %.12s)\n", i+1, net.Name, net.ID)
	}

	if len(opts.ExcludeList) > 0 {
		fmt.Printf("  Excluded patterns: %v\n", opts.ExcludeList)
	}

	if !opts.AutoConfirm && !confirm("\n  Remove these networks?") {
		fmt.Println("  Skipped")
		return
	}

	if opts.DryRun {
		fmt.Printf("  [DRY RUN] Would remove: %d networks\n", len(unusedList))
		return
	}

	analysis.Logger.Info("Removing unused networks", "count", len(unusedList))

	removed := 0
	for _, net := range unusedList {
		if err := cli.NetworkRemove(ctx, net.ID); err == nil {
			removed++
		} else {
			analysis.Logger.Warn("Failed to remove network", "name", net.Name, "error", err)
		}
	}

	summary.NetworksRemoved = removed

	fmt.Printf("  ✓ Removed: %d networks\n", removed)
}

func cleanUnusedVolumes(ctx context.Context, cli *client.Client, opts *analysis.CleanOptions, summary *analysis.CleanupSummary) {
	fmt.Println("\n[4/4] Unused Volumes")

	unusedList := analysis.ListUnusedVolumesFiltered(ctx, cli, opts)
	if len(unusedList) == 0 {
		fmt.Println("  No unused volumes found")
		return
	}

	fmt.Printf("  Found: %d unused volumes\n", len(unusedList))
	fmt.Println("  Risk Level: HIGH - Contains permanent data!")

	fmt.Println("\n  Volumes to remove:")
	for i, vol := range unusedList {
		fmt.Printf("    %d. %s\n", i+1, vol.Name)
		if i >= 9 {
			fmt.Printf("    ... and %d more\n", len(unusedList)-10)
			break
		}
	}

	if len(opts.ExcludeList) > 0 {
		fmt.Printf("  Excluded patterns: %v\n", opts.ExcludeList)
	}

	fmt.Println("\n  ⚠️  WARNING: This will PERMANENTLY delete volume data!")
	fmt.Println("  ⚠️  Make sure you have backups before proceeding!")

	if !opts.AutoConfirm && !confirm("\n  Are you ABSOLUTELY SURE you want to remove these volumes?") {
		fmt.Println("  Skipped (recommended)")
		return
	}

	if !opts.AutoConfirm {
		fmt.Print("  Type 'DELETE' to confirm: ")
		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(response)

		if response != "DELETE" {
			fmt.Println("  Cancelled")
			return
		}
	}

	if opts.DryRun {
		fmt.Printf("  [DRY RUN] Would remove: %d volumes\n", len(unusedList))
		return
	}

	analysis.Logger.Info("Removing unused volumes", "count", len(unusedList))

	removed := 0
	for _, vol := range unusedList {
		if err := cli.VolumeRemove(ctx, vol.Name, false); err == nil {
			removed++
		} else {
			analysis.Logger.Warn("Failed to remove volume", "name", vol.Name, "error", err)
		}
	}

	summary.VolumesRemoved = removed

	fmt.Printf("  ✓ Removed: %d volumes\n", removed)
}

func confirm(prompt string) bool {
	fmt.Print(prompt + " [y/N]: ")
	reader := bufio.NewReader(os.Stdin)
	response, _ := reader.ReadString('\n')
	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}

func toGB(bytes int64) float64 {
	return float64(bytes) / (1024 * 1024 * 1024)
}
