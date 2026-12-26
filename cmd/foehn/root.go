package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "foehn",
	Short: "Foehn is self-hostable PaaS built for deploying apps instantly from Git repositories.",
	Long: `Foehn is a lightweight, self-hostable Platform-as-a-Service (PaaS) designed to simplify the 
deployment of applications directly from Git repositories. It automates source code cloning,
container builds, port management, and reverse proxy routing, providing a seamless automated
deployment experience on local machine or private server.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
