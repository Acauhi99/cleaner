package analysis

import (
	"context"

	container "github.com/docker/docker/api/types/container"
	image "github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
	"github.com/docker/docker/client"
)

func ListDanglingImages(ctx context.Context, cli *client.Client) []image.Summary {
	images, err := cli.ImageList(ctx, image.ListOptions{All: true})
	if err != nil {
		return nil
	}

	usedImages := getUsedImages(ctx, cli)
	var dangling []image.Summary

	for _, img := range images {
		if len(img.RepoTags) == 0 && !usedImages[img.ID] {
			dangling = append(dangling, img)
		}
	}

	return dangling
}

func ListStoppedContainers(ctx context.Context, cli *client.Client) []container.Summary {
	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil
	}

	var stopped []container.Summary
	for _, c := range containers {
		if c.State != "running" && c.State != "restarting" {
			stopped = append(stopped, c)
		}
	}

	return stopped
}

func ListUnusedNetworks(ctx context.Context, cli *client.Client) []network.Summary {
	networks, err := cli.NetworkList(ctx, network.ListOptions{})
	if err != nil {
		return nil
	}

	systemNetworks := map[string]bool{
		"bridge": true,
		"host":   true,
		"none":   true,
	}

	var unused []network.Summary
	for _, net := range networks {
		if !systemNetworks[net.Name] && len(net.Containers) == 0 {
			unused = append(unused, net)
		}
	}

	return unused
}

func ListUnusedVolumes(ctx context.Context, cli *client.Client) []*volume.Volume {
	volumes, err := cli.VolumeList(ctx, volume.ListOptions{})
	if err != nil {
		return nil
	}

	usedVolumes := getUsedVolumes(ctx, cli)
	var unused []*volume.Volume

	for _, vol := range volumes.Volumes {
		if !usedVolumes[vol.Name] {
			unused = append(unused, vol)
		}
	}

	return unused
}
