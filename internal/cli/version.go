package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

const Version = "1.0.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Display the current Dexo version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Dexo version %s\n", Version)
	},
}
