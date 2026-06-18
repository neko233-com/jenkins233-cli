package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/neko233-com/jenkins233-cli/pkg/config"
	"github.com/spf13/cobra"
)

func newBackupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Backup and restore Jenkins jobs",
	}

	cmd.AddCommand(newBackupExportCmd())
	cmd.AddCommand(newBackupImportCmd())

	return cmd
}

func newBackupExportCmd() *cobra.Command {
	var project string
	var output string

	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export a Jenkins job configuration to XML",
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

			xml, err := s.BackupJob(job)
			if err != nil {
				return fmt.Errorf("failed to export job: %w", err)
			}

			outFile := filepath.Join(output, job+".xml")
			if err := os.WriteFile(outFile, xml, 0644); err != nil {
				return fmt.Errorf("failed to write file: %w", err)
			}

			fmt.Printf("Exported %s to %s\n", job, outFile)
			return nil
		},
	}

	cmd.Flags().StringVar(&project, "project", "", "Project name (required)")
	cmd.Flags().StringVar(&output, "output", ".", "Output directory")
	cmd.MarkFlagRequired("project")

	return cmd
}

func newBackupImportCmd() *cobra.Command {
	var file string
	var name string

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import a Jenkins job from XML configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.DefaultConfigPath()
			}

			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			xml, err := os.ReadFile(file)
			if err != nil {
				return fmt.Errorf("failed to read file: %w", err)
			}

			s, err := strategyFromConfig(cfg)
			if err != nil {
				return err
			}

			if err := s.RestoreJob(name, xml); err != nil {
				return fmt.Errorf("failed to import job: %w", err)
			}

			fmt.Printf("Imported job %s from %s\n", name, file)
			return nil
		},
	}

	cmd.Flags().StringVar(&file, "file", "", "XML file to import (required)")
	cmd.Flags().StringVar(&name, "name", "", "Job name for the imported job (required)")
	cmd.MarkFlagRequired("file")
	cmd.MarkFlagRequired("name")

	return cmd
}
