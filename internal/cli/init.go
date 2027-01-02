package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a project for Dexo",
	Long:  "Initialize the current project with a Dexo configuration.",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectDir, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("get current directory: %w", err)
		}

		dexoDir := filepath.Join(projectDir, ".dexo")
		configPath := filepath.Join(dexoDir, "config.yaml")

		if _, err := os.Stat(configPath); err == nil {
			return fmt.Errorf("Dexo configuration already exists at %s", configPath)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("check configuration: %w", err)
		}

		if err := os.Mkdir(dexoDir, 0700); err != nil {
			if !os.IsExist(err) {
				return fmt.Errorf("create Dexo directory: %w", err)
			}
		}

		dexoInfo, err := os.Lstat(dexoDir)
		if err != nil {
			return fmt.Errorf("inspect Dexo directory: %w", err)
		}

		if !dexoInfo.IsDir() || dexoInfo.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("Dexo path is not a safe directory: %s", dexoDir)
		}

		config := `version: "1"

project:
  name: "%s"
  type: "unknown"
  description: ""

environment:
  language: ""
  package_manager: ""

devops:
  docker:
    enabled: false
  ci:
    provider: ""
    enabled: false
  cd:
    provider: ""
    enabled: false
  kubernetes:
    enabled: false

security:
  secret_scanning: true
  dependency_scanning: true
  safe_generation: true
`

		projectName := filepath.Base(projectDir)
		configContent := fmt.Sprintf(config, projectName)

		file, err := os.OpenFile(
			configPath,
			os.O_WRONLY|os.O_CREATE|os.O_EXCL,
			0600,
		)
		if err != nil {
			return fmt.Errorf("create configuration file: %w", err)
		}

		if _, err := file.WriteString(configContent); err != nil {
			file.Close()
			os.Remove(configPath)
			return fmt.Errorf("write configuration: %w", err)
		}

		if err := file.Close(); err != nil {
			os.Remove(configPath)
			return fmt.Errorf("close configuration: %w", err)
		}

		fmt.Printf("Dexo initialized successfully in %s\n", projectDir)
		fmt.Printf("Configuration created: %s\n", configPath)

		return nil
	},
}
