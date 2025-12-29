package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"cleaner/internal/analysis"
	"cleaner/internal/cleanup"
	"cleaner/internal/output"

	"github.com/docker/docker/client"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile      string
	format       string
	quiet        bool
	dryRun       bool
	olderThan    string
	excludeList  []string
	autoConfirm  bool
	composeProject string
	onlyResource string
)

var rootCmd = &cobra.Command{
	Use:   "docker-cleaner",
	Short: "Docker Resource Scanner and Cleaner",
	Long:  `Scan Docker resources and identify unused containers, images, volumes, and networks.`,
	Run:   runScan,
}

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Interactive cleanup of Docker resources",
	Long:  `Interactively clean unused Docker resources with safety confirmations.`,
	Run:   runClean,
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.docker-cleaner.yaml)")
	rootCmd.PersistentFlags().StringVarP(&format, "format", "f", "text", "output format (text|json)")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress info messages")
	rootCmd.PersistentFlags().StringVar(&composeProject, "compose-project", "", "filter by docker-compose project")
	rootCmd.PersistentFlags().StringVar(&onlyResource, "only", "", "scan only specific resource (containers|images|volumes|networks)")

	cleanCmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be removed without actually removing")
	cleanCmd.Flags().StringVar(&olderThan, "older-than", "", "remove resources older than duration (e.g., 30d, 24h)")
	cleanCmd.Flags().StringSliceVar(&excludeList, "exclude", []string{}, "exclude patterns (can be used multiple times)")
	cleanCmd.Flags().BoolVarP(&autoConfirm, "yes", "y", false, "auto-confirm all prompts")

	rootCmd.AddCommand(cleanCmd)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName(".docker-cleaner")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil && !quiet {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}

func runScan(cmd *cobra.Command, args []string) {
	analysis.InitLogger(quiet)

	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to Docker: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := cli.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close Docker client: %v\n", err)
		}
	}()

	result := &analysis.ScanResult{
		Timestamp: time.Now(),
	}

	if format == "text" {
		output.Header()
	}

	if onlyResource == "" || onlyResource == "containers" {
		if containerStats, err := analysis.AnalyzeContainers(ctx, cli); err == nil {
			result.Containers = containerStats
			if format == "text" {
				output.PrintContainerStats(containerStats)
			}
		} else {
			fmt.Fprintf(os.Stderr, "Error analyzing containers: %v\n", err)
		}
	}

	if onlyResource == "" || onlyResource == "images" {
		if imageStats, err := analysis.AnalyzeImages(ctx, cli); err == nil {
			result.Images = imageStats
			if format == "text" {
				output.PrintImageStats(imageStats)
			}
		} else {
			fmt.Fprintf(os.Stderr, "Error analyzing images: %v\n", err)
		}
	}

	if onlyResource == "" || onlyResource == "volumes" {
		if volumeStats, err := analysis.AnalyzeVolumes(ctx, cli); err == nil {
			result.Volumes = volumeStats
			if format == "text" {
				output.PrintVolumeStats(volumeStats)
			}
		} else {
			fmt.Fprintf(os.Stderr, "Error analyzing volumes: %v\n", err)
		}
	}

	if onlyResource == "" || onlyResource == "networks" {
		if networkStats, err := analysis.AnalyzeNetworks(ctx, cli); err == nil {
			result.Networks = networkStats
			if format == "text" {
				output.PrintNetworkStats(networkStats)
			}
		} else {
			fmt.Fprintf(os.Stderr, "Error analyzing networks: %v\n", err)
		}
	}

	if format == "json" {
		if err := output.PrintJSON(result); err != nil {
			fmt.Fprintf(os.Stderr, "Error formatting JSON: %v\n", err)
			os.Exit(1)
		}
	} else {
		output.SafetyNotes()
		output.CleanupCommands()
	}
}

func runClean(cmd *cobra.Command, args []string) {
	analysis.InitLogger(quiet)

	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to Docker: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := cli.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to close Docker client: %v\n", err)
		}
	}()

	opts := &analysis.CleanOptions{
		DryRun:      dryRun,
		ExcludeList: excludeList,
		AutoConfirm: autoConfirm,
	}

	// Parse older-than duration
	if olderThan != "" {
		duration, err := parseDuration(olderThan)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid duration format: %v\n", err)
			os.Exit(1)
		}
		opts.OlderThan = duration
	}

	// Load config file settings if available
	if viper.IsSet("auto_clean.containers.exclude") {
		configExclude := viper.GetStringSlice("auto_clean.containers.exclude")
		opts.ExcludeList = append(opts.ExcludeList, configExclude...)
	}

	summary := cleanup.Interactive(ctx, cli, opts)

	if format == "json" {
		if err := output.PrintSummaryJSON(summary); err != nil {
			fmt.Fprintf(os.Stderr, "Error formatting JSON: %v\n", err)
			os.Exit(1)
		}
	}
}

func parseDuration(s string) (time.Duration, error) {
	// Support formats like "30d", "24h", "7d"
	if strings.HasSuffix(s, "d") {
		days := strings.TrimSuffix(s, "d")
		var d int
		_, err := fmt.Sscanf(days, "%d", &d)
		if err != nil {
			return 0, err
		}
		return time.Duration(d) * 24 * time.Hour, nil
	}
	return time.ParseDuration(s)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
