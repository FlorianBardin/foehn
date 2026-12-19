package main

import (
	"context"
	"fmt"
	"log"

	"github.com/FlorianBardin/foehn/internal/api"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(rmCmd)
}

var rmCmd = &cobra.Command{
	Use:   "rm <app-id>",
	Short: "Remove an application",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		cli := api.NewDaemonClient("http://localhost:4805")
		err := cli.Remove(ctx, args[0])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s deleted\n", args[0])
	},
}
