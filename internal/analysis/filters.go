package analysis

import (
	"context"
	"strings"
	"time"

	container "github.com/docker/docker/api/types/container"
	image "github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
	"github.com/docker/docker/client"
)

func FilterContainersByAge(containers []container.Summary, olderThan time.Duration) []container.Summary {
	if olderThan == 0 {
		return containers
	}

	cutoff := time.Now().Add(-olderThan)
	var filtered []container.Summary

	for _, c := range containers {
		if time.Unix(c.Created, 0).Before(cutoff) {
			filtered = append(filtered, c)
		}
	}

	return filtered
}

func FilterByExcludeList(names []string, excludeList []string) []string {
	if len(excludeList) == 0 {
		return names
	}

	var filtered []string
	for _, name := range names {
		excluded := false
		for _, pattern := range excludeList {
			if strings.Contains(name, pattern) {
				excluded = true
				break
			}
		}
		if !excluded {
			filtered = append(filtered, name)
		}
	}

	return filtered
}

func ListStoppedContainersFiltered(ctx context.Context, cli *client.Client, opts *CleanOptions) []container.Summary {
	containers := ListStoppedContainers(ctx, cli)
	
	if opts.OlderThan > 0 {
		containers = FilterContainersByAge(containers, opts.OlderThan)
	}

	if len(opts.ExcludeList) > 0 {
		var filtered []container.Summary
		for _, c := range containers {
			name := ""
			if len(c.Names) > 0 {
				name = strings.TrimPrefix(c.Names[0], "/")
			}
			
			excluded := false
			for _, pattern := range opts.ExcludeList {
				if strings.Contains(name, pattern) {
					excluded = true
					break
				}
			}
			
			if !excluded {
				filtered = append(filtered, c)
			}
		}
		containers = filtered
	}

	return containers
}

func ListDanglingImagesFiltered(ctx context.Context, cli *client.Client, opts *CleanOptions) []image.Summary {
	images := ListDanglingImages(ctx, cli)
	
	if opts.OlderThan > 0 {
		var filtered []image.Summary
		cutoff := time.Now().Add(-opts.OlderThan)
		
		for _, img := range images {
			if time.Unix(img.Created, 0).Before(cutoff) {
				filtered = append(filtered, img)
			}
		}
		images = filtered
	}

	return images
}

func ListUnusedVolumesFiltered(ctx context.Context, cli *client.Client, opts *CleanOptions) []*volume.Volume {
	volumes := ListUnusedVolumes(ctx, cli)
	
	if len(opts.ExcludeList) > 0 {
		var filtered []*volume.Volume
		for _, vol := range volumes {
			excluded := false
			for _, pattern := range opts.ExcludeList {
				if strings.Contains(vol.Name, pattern) {
					excluded = true
					break
				}
			}
			
			if !excluded {
				filtered = append(filtered, vol)
			}
		}
		volumes = filtered
	}

	return volumes
}

func ListUnusedNetworksFiltered(ctx context.Context, cli *client.Client, opts *CleanOptions) []network.Summary {
	networks := ListUnusedNetworks(ctx, cli)
	
	if len(opts.ExcludeList) > 0 {
		var filtered []network.Summary
		for _, net := range networks {
			excluded := false
			for _, pattern := range opts.ExcludeList {
				if strings.Contains(net.Name, pattern) {
					excluded = true
					break
				}
			}
			
			if !excluded {
				filtered = append(filtered, net)
			}
		}
		networks = filtered
	}

	return networks
}

