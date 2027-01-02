package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestInitCmdCreatesConfig(t *testing.T) {
	projectDir := t.TempDir()

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(projectDir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(originalDir)

	err = initCmd.RunE(&cobra.Command{}, []string{})
	if err != nil {
		t.Fatalf("expected initialization to succeed, got: %v", err)
	}

	configPath := filepath.Join(projectDir, ".dexo", "config.yaml")

	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("expected config.yaml to exist: %v", err)
	}

	config := string(content)

	if !strings.Contains(config, `name: "`+filepath.Base(projectDir)+`"`) {
		t.Error("configuration does not contain the expected project name")
	}

	if !strings.Contains(config, `secret_scanning: true`) {
		t.Error("secret scanning should be enabled by default")
	}
}

func TestInitCmdDoesNotOverwriteExistingConfig(t *testing.T) {
	projectDir := t.TempDir()

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(projectDir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(originalDir)

	dexoDir := filepath.Join(projectDir, ".dexo")

	if err := os.Mkdir(dexoDir, 0700); err != nil {
		t.Fatal(err)
	}

	configPath := filepath.Join(dexoDir, "config.yaml")
	originalContent := "existing configuration"

	if err := os.WriteFile(configPath, []byte(originalContent), 0600); err != nil {
		t.Fatal(err)
	}

	err = initCmd.RunE(&cobra.Command{}, []string{})
	if err == nil {
		t.Fatal("expected initialization to fail when config already exists")
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(content) != originalContent {
		t.Error("existing configuration was modified")
	}
}
func TestInitCmdRejectsSymlinkedDexoDirectory(t *testing.T) {
	projectDir := t.TempDir()
	externalDir := t.TempDir()

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(projectDir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(originalDir)

	dexoPath := filepath.Join(projectDir, ".dexo")

	if err := os.Symlink(externalDir, dexoPath); err != nil {
		t.Skipf("cannot create symlink on this system: %v", err)
	}

	err = initCmd.RunE(&cobra.Command{}, []string{})
	if err == nil {
		t.Fatal("expected initialization to reject a symlinked .dexo directory")
	}

	configPath := filepath.Join(externalDir, "config.yaml")

	if _, err := os.Lstat(configPath); !os.IsNotExist(err) {
		t.Error("Dexo unexpectedly created a configuration through the symlink")
	}
}
