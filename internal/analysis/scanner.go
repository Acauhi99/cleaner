package analysis

import (
	"context"

	container "github.com/docker/docker/api/types/container"
	image "github.com/docker/docker/api/types/image"
	network "github.com/docker/docker/api/types/network"
	volume "github.com/docker/docker/api/types/volume"
	"github.com/docker/docker/client"
)

func AnalyzeContainers(ctx context.Context, cli *client.Client) (*ContainerStats, error) {
	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, err
	}

	stats := &ContainerStats{Total: len(containers)}
	for _, c := range containers {
		switch c.State {
		case "running":
			stats.Running++
		case "restarting":
			stats.Restarting++
		default:
			stats.Stopped++
		}
	}

	return stats, nil
}

func AnalyzeImages(ctx context.Context, cli *client.Client) (*ImageStats, error) {
	images, err := cli.ImageList(ctx, image.ListOptions{All: true})
	if err != nil {
		return nil, err
	}

	usedImages := getUsedImages(ctx, cli)
	stats := &ImageStats{Total: len(images)}

	for _, img := range images {
		stats.TotalSize += img.Size
		isDangling := len(img.RepoTags) == 0
		isUnused := !usedImages[img.ID]

		if isDangling {
			stats.Dangling++
			if isUnused {
				stats.SafeToRemove++
				stats.PotentialSaving += img.Size
			}
		}
		if isUnused {
			stats.Unused++
		}
	}

	stats.Used = stats.Total - stats.Unused
	return stats, nil
}

func AnalyzeVolumes(ctx context.Context, cli *client.Client) (*VolumeStats, error) {
	volumes, err := cli.VolumeList(ctx, volume.ListOptions{})
	if err != nil {
		return nil, err
	}

	usedVolumes := getUsedVolumes(ctx, cli)
	stats := &VolumeStats{Total: len(volumes.Volumes)}

	for _, v := range volumes.Volumes {
		if usedVolumes[v.Name] {
			stats.InUse++
		} else {
			stats.Unused++
		}
	}

	return stats, nil
}

func AnalyzeNetworks(ctx context.Context, cli *client.Client) (*NetworkStats, error) {
	networks, err := cli.NetworkList(ctx, network.ListOptions{})
	if err != nil {
		return nil, err
	}

	systemNetworks := map[string]bool{
		"bridge": true,
		"host":   true,
		"none":   true,
	}

	stats := &NetworkStats{Total: len(networks)}

	for _, net := range networks {
		if systemNetworks[net.Name] {
			stats.System++
		} else {
			stats.Custom++
			if len(net.Containers) == 0 {
				stats.UnusedCustom++
			}
		}
	}

	return stats, nil
}

func getUsedImages(ctx context.Context, cli *client.Client) map[string]bool {
	usedImages := make(map[string]bool)
	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return usedImages
	}

	for _, c := range containers {
		usedImages[c.ImageID] = true
		inspect, err := cli.ContainerInspect(ctx, c.ID)
		if err == nil && inspect.Image != "" {
			usedImages[inspect.Image] = true
		}
	}

	return usedImages
}

func getUsedVolumes(ctx context.Context, cli *client.Client) map[string]bool {
	usedVolumes := make(map[string]bool)
	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return usedVolumes
	}

	for _, c := range containers {
		inspect, err := cli.ContainerInspect(ctx, c.ID)
		if err == nil {
			for _, mount := range inspect.Mounts {
				if mount.Type == "volume" {
					usedVolumes[mount.Name] = true
				}
			}
		}
	}

	return usedVolumes
}
