package analysis

import "time"

type CleanOptions struct {
	DryRun      bool
	OlderThan   time.Duration
	ExcludeList []string
	Labels      map[string]string
	AutoConfirm bool
}

type OutputFormat string

const (
	FormatText OutputFormat = "text"
	FormatJSON OutputFormat = "json"
)

type ScanResult struct {
	Containers *ContainerStats `json:"containers"`
	Images     *ImageStats     `json:"images"`
	Volumes    *VolumeStats    `json:"volumes"`
	Networks   *NetworkStats   `json:"networks"`
	Timestamp  time.Time       `json:"timestamp"`
}

type CleanupSummary struct {
	ContainersRemoved int     `json:"containers_removed"`
	ImagesRemoved     int     `json:"images_removed"`
	VolumesRemoved    int     `json:"volumes_removed"`
	NetworksRemoved   int     `json:"networks_removed"`
	SpaceFreed        int64   `json:"space_freed_bytes"`
	Duration          float64 `json:"duration_seconds"`
}
