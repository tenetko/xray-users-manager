package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
	"github.com/tenetko/xray-users-manager/internal/inbounds"
	"github.com/tenetko/xray-users-manager/internal/users"
)

func NewAddCmd(usersConfig *users.UsersConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "add [users...]",
		Short: "Add new users",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Adding users: %v\n\n", args)

			newUserNames, err := usersConfig.AddNewUsers(args)
			if err != nil {
				log.Fatal(err)
			}

			if len(newUserNames) != 0 {
				commitMessage := fmt.Sprintf("(feat) added %s users: %v", os.Getenv("VPN_NAME"), newUserNames)
				if err := SaveAndSync(usersConfig, commitMessage); err != nil {
					log.Fatal(err)
				}
			}
		},
	}
}

func NewDeleteCmd(usersConfig *users.UsersConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "delete [users...]",
		Short: "Delete existing users",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Deleting users: %v\n\n", args)

			deletedUsers := usersConfig.DeleteUsers(args)

			if err := usersConfig.WriteUserNamesToConfigFile(); err != nil {
				log.Fatal(err)
			}

			if err := inbounds.MakeNewExternalSecretManifest(usersConfig); err != nil {
				log.Fatal(err)
			}

			deletedUsersList := make([]string, 0, len(deletedUsers))
			for user := range deletedUsers {
				deletedUsersList = append(deletedUsersList, user)
			}

			if len(deletedUsersList) != 0 {
				commitMessage := fmt.Sprintf("(chore) deleted %s users: %v", os.Getenv("VPN_NAME"), deletedUsersList)
				if err := GitPush(commitMessage); err != nil {
					log.Fatal("failed to execute Git operations: %w", err)
				}
			}
		},
	}
}

func NewShowCmd(usersConfig *users.UsersConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "show [user]",
		Short: "Show all users or show a specific user's connection string",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) == 0 {
				usersConfig.ShowExistingUsers()
			} else {
				usersConfig.GenerateConnectionString(args[0])
			}
		},
	}
}

func NewVersionCmd(currentVersion string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version number",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(currentVersion)
		},
	}
}
