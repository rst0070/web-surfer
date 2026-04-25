package cmd

import (
	"fmt"

	"github.com/rst0070/web-surfer/cmd/surf"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "wsurf <command>",
	Short: "Web Surfer is a tool for crawling the web",
	Long:  `Web Surfer is a tool for crawling the web and extracting information from it.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		command := args[0]
		fmt.Println("Running command:", command)
	},
}

func Execute() {
	rootCmd.AddCommand(surf.SurfCmd)
	rootCmd.Execute()
}
