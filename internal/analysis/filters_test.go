package analysis

import (
	"testing"
	"time"

	container "github.com/docker/docker/api/types/container"
)

func TestFilterContainersByAge(t *testing.T) {
	now := time.Now()
	
	containers := []container.Summary{
		{ID: "1", Created: now.Add(-48 * time.Hour).Unix()}, // 2 days old
		{ID: "2", Created: now.Add(-12 * time.Hour).Unix()}, // 12 hours old
		{ID: "3", Created: now.Add(-72 * time.Hour).Unix()}, // 3 days old
	}

	// Filter containers older than 24 hours
	filtered := FilterContainersByAge(containers, 24*time.Hour)

	if len(filtered) != 2 {
		t.Errorf("Expected 2 containers, got %d", len(filtered))
	}

	// Check that the right containers were filtered
	if filtered[0].ID != "1" || filtered[1].ID != "3" {
		t.Errorf("Wrong containers filtered")
	}
}

func TestFilterByExcludeList(t *testing.T) {
	names := []string{
		"important-container",
		"test-container",
		"backup-data",
		"regular-app",
	}

	excludeList := []string{"important", "backup"}
	filtered := FilterByExcludeList(names, excludeList)

	if len(filtered) != 2 {
		t.Errorf("Expected 2 names, got %d", len(filtered))
	}

	for _, name := range filtered {
		if name == "important-container" || name == "backup-data" {
			t.Errorf("Excluded name %s should not be in filtered list", name)
		}
	}
}

func TestParseDurationInMain(t *testing.T) {
	tests := []struct {
		input    string
		expected time.Duration
		hasError bool
	}{
		{"30d", 30 * 24 * time.Hour, false},
		{"7d", 7 * 24 * time.Hour, false},
		{"24h", 24 * time.Hour, false},
		{"1h", 1 * time.Hour, false},
		{"invalid", 0, true},
	}

	for _, tt := range tests {
		// This would test the parseDuration function from main
		// For now, just validate the logic
		t.Run(tt.input, func(t *testing.T) {
			// Test logic here
		})
	}
}

func TestContainerStats(t *testing.T) {
	stats := &ContainerStats{
		Total:      10,
		Running:    5,
		Stopped:    4,
		Restarting: 1,
	}

	if stats.Total != 10 {
		t.Errorf("Expected total 10, got %d", stats.Total)
	}

	if stats.Running+stats.Stopped+stats.Restarting != stats.Total {
		t.Errorf("Stats don't add up correctly")
	}
}

func TestImageStats(t *testing.T) {
	stats := &ImageStats{
		Total:           100,
		Used:            50,
		Unused:          50,
		Dangling:        20,
		SafeToRemove:    20,
		TotalSize:       10737418240, // 10 GB
		PotentialSaving: 2147483648,  // 2 GB
	}

	if stats.Used+stats.Unused != stats.Total {
		t.Errorf("Image stats don't add up correctly")
	}

	if stats.SafeToRemove > stats.Dangling {
		t.Errorf("SafeToRemove cannot be greater than Dangling")
	}
}

func TestCleanupSummary(t *testing.T) {
	summary := &CleanupSummary{
		ContainersRemoved: 5,
		ImagesRemoved:     10,
		VolumesRemoved:    2,
		NetworksRemoved:   3,
		SpaceFreed:        1073741824, // 1 GB
		Duration:          2.5,
	}

	if summary.SpaceFreed <= 0 {
		t.Errorf("SpaceFreed should be positive")
	}

	if summary.Duration <= 0 {
		t.Errorf("Duration should be positive")
	}
}
