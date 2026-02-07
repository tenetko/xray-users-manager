package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/tenetko/xray-users-manager/internal/inbounds"
	"github.com/tenetko/xray-users-manager/internal/users"
)

func SaveAndSync(usersConfig *users.UsersConfig, commitMessage string) error {
	if err := usersConfig.WriteUserNamesToConfigFile(); err != nil {
		return fmt.Errorf("failed to save users config: %w", err)
	}

	if err := inbounds.MakeNewExternalSecretManifest(usersConfig); err != nil {
		return fmt.Errorf("failed to update ExternalSecret manifest: %w", err)
	}

	if err := GitPush(commitMessage); err != nil {
		log.Fatal("failed to execute Git operations: %w", err)
	}

	return nil
}

func runGitCommand(repoDir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoDir

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git command '%v' failed: %w", args, err)
	}

	return nil
}

func GitPush(commitMsg string) error {
	repoDir := os.Getenv("REPO_DIR")
	if repoDir == "" {
		return fmt.Errorf("REPO_DIR environment variable is not set")
	}

	fmt.Printf("Executing Git commands in %s\n", repoDir)

	if err := runGitCommand(repoDir, "add", "."); err != nil {
		return err
	}

	// We ignore the error here specifically
	// because if there is nothing to commit (clean working tree),
	// git returns exit code 1.
	_ = runGitCommand(repoDir, "commit", "-m", commitMsg)

	if err := runGitCommand(repoDir, "push"); err != nil {
		return err
	}

	return nil
}
