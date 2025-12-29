package analysis

type ContainerStats struct {
	Total      int
	Running    int
	Stopped    int
	Restarting int
}

type ImageStats struct {
	Total           int
	Used            int
	Unused          int
	Dangling        int
	SafeToRemove    int
	TotalSize       int64
	PotentialSaving int64
}

type VolumeStats struct {
	Total  int
	InUse  int
	Unused int
}

type NetworkStats struct {
	Total        int
	System       int
	Custom       int
	UnusedCustom int
}
