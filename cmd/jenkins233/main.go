package main

import (
	"fmt"
	"os"

	"github.com/neko233-com/jenkins233-cli/internal/version"
	"github.com/neko233-com/jenkins233-cli/pkg/config"
	"github.com/neko233-com/jenkins233-cli/pkg/jenkins"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "jenkins233",
	Short:   "A stable, cross-version compatible Jenkins CLI",
	Long:    `jenkins233 replaces the official Jenkins CLI with a stable, cross-version compatible alternative.`,
	Version: version.Version,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.PersistentFlags().StringP("config", "c", "", "Config file (default: ~/.jenkins233/config.yaml)")

	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(newAuthCmd())
	rootCmd.AddCommand(newBuildCmd())
	rootCmd.AddCommand(newJobCmd())
	rootCmd.AddCommand(newBackupCmd())
	rootCmd.AddCommand(newConfigCmd())
	rootCmd.AddCommand(newUpdateCmd())
}

func strategyFromConfig(cfg *config.Config) (jenkins.Strategy, error) {
	if cfg.Jenkins.URL == "" {
		return nil, fmt.Errorf("jenkins URL not configured")
	}
	if cfg.Jenkins.Auth.Username == "" || cfg.Jenkins.Auth.Token == "" {
		return nil, fmt.Errorf("auth credentials not configured")
	}

	client := jenkins.NewClient(cfg.Jenkins.URL, cfg.Jenkins.Auth.Username, cfg.Jenkins.Auth.Token)

	info, err := client.DetectVersion()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Jenkins: %w", err)
	}

	return jenkins.NewStrategy(client, info.Version)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("jenkins233 %s\n", version.Version)
		fmt.Printf("Commit: %s\n", version.Commit)
		fmt.Printf("Built:  %s\n", version.Date)
	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
