package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "dexo",
	Short: "Dexo - DevOps automation CLI",
	Long: `Dexo is a secure DevOps automation CLI tool.

It helps developers analyze projects and generate
DevOps configurations for Docker, CI/CD and Kubernetes.`,
}

var aboutCmd = &cobra.Command{
	Use:   "about",
	Short: "Display information about Dexo",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Dexo - Secure DevOps Automation CLI")
		fmt.Println("Version: 1.0.0")
		fmt.Println("Built with Go")
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(aboutCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(initCmd)
}
