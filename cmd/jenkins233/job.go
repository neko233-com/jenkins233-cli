package main

import (
	"fmt"

	"github.com/neko233-com/jenkins233-cli/pkg/config"
	"github.com/spf13/cobra"
)

func newJobCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "job",
		Short: "Manage Jenkins jobs",
	}

	cmd.AddCommand(newJobListCmd())
	cmd.AddCommand(newJobDeleteCmd())

	return cmd
}

func newJobListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all Jenkins jobs",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.DefaultConfigPath()
			}

			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			s, err := strategyFromConfig(cfg)
			if err != nil {
				return err
			}

			jobs, err := s.ListJobs()
			if err != nil {
				return fmt.Errorf("failed to list jobs: %w", err)
			}

			for _, j := range jobs {
				fmt.Printf("%-40s [%s]\n", j.Name, j.Color)
			}
			return nil
		},
	}
}

func newJobDeleteCmd() *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a Jenkins job",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.DefaultConfigPath()
			}

			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			s, err := strategyFromConfig(cfg)
			if err != nil {
				return err
			}

			if err := s.DeleteJob(name); err != nil {
				return fmt.Errorf("failed to delete job: %w", err)
			}

			fmt.Printf("Job %s deleted\n", name)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Job name (required)")
	cmd.MarkFlagRequired("name")

	return cmd
}
