package main

import (
	"fmt"

	"github.com/neko233-com/jenkins233-cli/pkg/config"
	"github.com/spf13/cobra"
)

func newBuildCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "build",
		Short: "Manage Jenkins builds",
	}

	cmd.AddCommand(newBuildTriggerCmd())
	cmd.AddCommand(newBuildStatusCmd())
	cmd.AddCommand(newBuildLogsCmd())

	return cmd
}

func newBuildTriggerCmd() *cobra.Command {
	var project string

	cmd := &cobra.Command{
		Use:   "trigger",
		Short: "Trigger a build for a project",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.DefaultConfigPath()
			}

			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			job := resolveJob(cfg, project)

			s, err := strategyFromConfig(cfg)
			if err != nil {
				return err
			}

			if err := s.TriggerBuild(job); err != nil {
				return fmt.Errorf("failed to trigger build: %w", err)
			}

			fmt.Printf("Build triggered for %s\n", job)
			return nil
		},
	}

	cmd.Flags().StringVar(&project, "project", "", "Project name (required)")
	cmd.MarkFlagRequired("project")

	return cmd
}

func newBuildStatusCmd() *cobra.Command {
	var project string
	var number int64

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Get build status",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.DefaultConfigPath()
			}

			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			job := resolveJob(cfg, project)

			s, err := strategyFromConfig(cfg)
			if err != nil {
				return err
			}

			status, err := s.GetBuildStatus(job, number)
			if err != nil {
				return fmt.Errorf("failed to get build status: %w", err)
			}

			fmt.Printf("Build #%d: %s (building: %v, duration: %dms)\n",
				status.Number, status.Result, status.Building, status.Duration)
			return nil
		},
	}

	cmd.Flags().StringVar(&project, "project", "", "Project name (required)")
	cmd.Flags().Int64Var(&number, "number", 0, "Build number (0 for latest)")
	cmd.MarkFlagRequired("project")

	return cmd
}

func newBuildLogsCmd() *cobra.Command {
	var project string
	var number int64

	cmd := &cobra.Command{
		Use:   "logs",
		Short: "Get build console logs",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.DefaultConfigPath()
			}

			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			job := resolveJob(cfg, project)

			s, err := strategyFromConfig(cfg)
			if err != nil {
				return err
			}

			logs, err := s.GetBuildLog(job, number)
			if err != nil {
				return fmt.Errorf("failed to get build log: %w", err)
			}

			fmt.Print(string(logs))
			return nil
		},
	}

	cmd.Flags().StringVar(&project, "project", "", "Project name (required)")
	cmd.Flags().Int64Var(&number, "number", 0, "Build number (0 for latest)")
	cmd.MarkFlagRequired("project")

	return cmd
}

func resolveJob(cfg *config.Config, project string) string {
	for _, p := range cfg.Projects {
		if p.Name == project {
			if p.Job != "" {
				return p.Job
			}
			return p.Name
		}
	}
	return project
}
