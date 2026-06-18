package main

import (
	"fmt"

	"github.com/neko233-com/jenkins233-cli/pkg/auth"
	"github.com/neko233-com/jenkins233-cli/pkg/config"
	"github.com/spf13/cobra"
)

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication credentials",
	}

	cmd.AddCommand(newAuthLoginCmd())
	cmd.AddCommand(newAuthStatusCmd())

	return cmd
}

func newAuthLoginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Login to Jenkins and create an API token",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.DefaultConfigPath()
			}

			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			var password string
			fmt.Print("Password: ")
			if _, err := fmt.Scanln(&password); err != nil {
				return fmt.Errorf("failed to read password: %w", err)
			}

			if err := auth.Login(cfg, password); err != nil {
				return fmt.Errorf("login failed: %w", err)
			}

			if err := config.Save(cfg, cfgPath); err != nil {
				return fmt.Errorf("failed to save config: %w", err)
			}

			fmt.Println("Login successful. API token saved.")
			return nil
		},
	}
}

func newAuthStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show current authentication status",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.DefaultConfigPath()
			}

			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			fmt.Printf("URL:            %s\n", cfg.Jenkins.URL)
			fmt.Printf("Username:       %s\n", cfg.Jenkins.Auth.Username)
			fmt.Printf("Auth Method:    %s\n", cfg.Jenkins.Auth.Method)

			if cfg.Jenkins.Auth.Token == "" {
				fmt.Println("Status:         Not authenticated (no token)")
				return nil
			}

			info, err := auth.Verify(cfg)
			if err != nil {
				fmt.Printf("Status:         Verification failed: %v\n", err)
				return nil
			}

			fmt.Printf("Server Version: %s\n", info.Version)
			fmt.Println("Status:         Authenticated")
			return nil
		},
	}
}
