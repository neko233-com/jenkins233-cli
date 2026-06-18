package main

import (
	"fmt"

	"github.com/neko233-com/jenkins233-cli/pkg/config"
	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration",
	}

	cmd.AddCommand(newConfigInitCmd())
	cmd.AddCommand(newConfigValidateCmd())

	return cmd
}

func newConfigInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create a default configuration file",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.DefaultConfigPath()
			}

			cfg := &config.Config{
				Jenkins: config.JenkinsConfig{
					URL: "http://localhost:8080",
					Auth: config.AuthConfig{
						Method: "token",
					},
				},
			}

			if err := config.Save(cfg, cfgPath); err != nil {
				return fmt.Errorf("failed to create config: %w", err)
			}

			fmt.Printf("Config created at %s\n", cfgPath)
			return nil
		},
	}
}

func newConfigValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Validate the configuration file",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.DefaultConfigPath()
			}

			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("config validation failed: %w", err)
			}

			var errors []string

			if cfg.Jenkins.URL == "" {
				errors = append(errors, "jenkins.url is required")
			}
			if cfg.Jenkins.Auth.Username == "" {
				errors = append(errors, "jenkins.auth.username is required")
			}

			if len(errors) > 0 {
				fmt.Println("Validation errors:")
				for _, e := range errors {
					fmt.Printf("  - %s\n", e)
				}
				return fmt.Errorf("config is invalid")
			}

			fmt.Println("Config is valid")
			return nil
		},
	}
}
