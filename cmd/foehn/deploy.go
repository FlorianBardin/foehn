package main

import (
	"context"
	"fmt"
	"log"

	"github.com/FlorianBardin/foehn/internal/api"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(deployCmd)
}

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy a new application",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		cli := api.NewDaemonClient("http://localhost:4805")
		deployResponse, err := cli.Deploy(ctx, args[0])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Url: %s\n", deployResponse.Url)
		fmt.Printf("App ID: %s\n", deployResponse.Id)
	},
}
