package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newUpdateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "Update jenkins233-cli to the latest version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Update functionality will be available via goreleaser.")
			fmt.Println("Please visit https://github.com/neko233-com/jenkins233-cli/releases")
			fmt.Println("to download the latest version.")
		},
	}
}
