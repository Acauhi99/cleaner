package output

import (
	"fmt"

	"cleaner/internal/analysis"
)

func Header() {
	fmt.Println("Docker Resource Scanner")
	fmt.Println("=======================")
	fmt.Println()
}

func PrintContainerStats(stats *analysis.ContainerStats) {
	fmt.Println("[CONTAINERS]")
	fmt.Printf("  Total: %d\n", stats.Total)
	fmt.Printf("  Running: %d\n", stats.Running)
	fmt.Printf("  Stopped: %d\n", stats.Stopped)

	if stats.Restarting > 0 {
		fmt.Printf("  Restarting: %d\n", stats.Restarting)
	}

	if stats.Stopped > 0 {
		fmt.Printf("  Safe to remove: %d stopped containers\n", stats.Stopped)
		fmt.Println("  Warning: Verify containers don't have important data before removing")
	} else {
		fmt.Println("  Status: All containers are running")
	}
	fmt.Println()
}

func PrintImageStats(stats *analysis.ImageStats) {
	fmt.Println("[IMAGES]")
	fmt.Printf("  Total: %d (%.2f GB)\n", stats.Total, toGB(stats.TotalSize))
	fmt.Printf("  Used by containers: %d\n", stats.Used)
	fmt.Printf("  Unused: %d\n", stats.Unused)
	fmt.Printf("  Dangling (<none>): %d\n", stats.Dangling)
	fmt.Printf("  Safe to remove: %d dangling images\n", stats.SafeToRemove)

	if stats.Unused > 0 || stats.Dangling > 0 {
		fmt.Printf("  Potential savings: %.2f GB (dangling only)\n", toGB(stats.PotentialSaving))
		fmt.Println("  Warning: Tagged images may be needed for rebuilds or rollbacks")
	}
	fmt.Println()
}

func PrintVolumeStats(stats *analysis.VolumeStats) {
	fmt.Println("[VOLUMES]")
	fmt.Printf("  Total: %d\n", stats.Total)
	fmt.Printf("  In use: %d\n", stats.InUse)
	fmt.Printf("  Unused: %d\n", stats.Unused)

	if stats.Unused > 0 {
		fmt.Printf("  Safe to remove: %d volumes not attached to containers\n", stats.Unused)
		fmt.Println("  CRITICAL: Volume data is PERMANENT. Backup before removing!")
	} else {
		fmt.Println("  Status: All volumes are in use")
	}
	fmt.Println()
}

func PrintNetworkStats(stats *analysis.NetworkStats) {
	fmt.Println("[NETWORKS]")
	fmt.Printf("  Total: %d\n", stats.Total)
	fmt.Printf("  System: %d (bridge, host, none)\n", stats.System)
	fmt.Printf("  Custom: %d\n", stats.Custom)
	fmt.Printf("  Unused custom: %d\n", stats.UnusedCustom)

	if stats.UnusedCustom > 0 {
		fmt.Printf("  Safe to remove: %d custom networks with no containers\n", stats.UnusedCustom)
	} else if stats.Custom > 0 {
		fmt.Println("  Status: All custom networks are in use")
	} else {
		fmt.Println("  Status: Only system networks present")
	}
	fmt.Println()
}

func SafetyNotes() {
	fmt.Println("[SAFETY NOTES]")
	fmt.Println("  - Containers: Only stopped containers are safe to remove")
	fmt.Println("  - Images: Dangling images are safest; tagged images may be needed")
	fmt.Println("  - Volumes: ALWAYS backup data before removing volumes")
	fmt.Println("  - Networks: Only remove custom networks with no containers")
}

func CleanupCommands() {
	fmt.Println("\nNext Steps:")
	fmt.Println("  ./docker-cleaner clean  # Start interactive cleanup")
	fmt.Println("\nManual Commands:")
	fmt.Println("  docker container prune  # Remove stopped containers")
	fmt.Println("  docker image prune      # Remove dangling images (safest)")
	fmt.Println("  docker volume prune     # Remove unused volumes (DANGEROUS!)")
	fmt.Println("  docker network prune    # Remove unused networks")
}

func toGB(bytes int64) float64 {
	return float64(bytes) / (1024 * 1024 * 1024)
}
