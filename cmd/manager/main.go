package main

import (
	"log"

	"github.com/spf13/cobra"
	"github.com/tenetko/xray-users-manager/internal/users"
)

var version = "dev"

func main() {
	usersConfig, err := users.GetUsersConfig()
	if err != nil {
		log.Fatal(err)
	}

	rootCmd := &cobra.Command{
		Use:     "xray-users-manager",
		Short:   "Manage Xray VPN users via GitOps",
		Version: version,
	}

	rootCmd.AddCommand(NewAddCmd(usersConfig))
	rootCmd.AddCommand(NewDeleteCmd(usersConfig))
	rootCmd.AddCommand(NewShowCmd(usersConfig))
	rootCmd.AddCommand(NewVersionCmd(version))

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
