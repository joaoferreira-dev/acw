package cmd

import (
	"github.com/joaoferreira-dev/acw/internal/aws"
	"github.com/spf13/cobra"
)

var costCommand = &cobra.Command{
	Use:   "cost",
	Short: "Get view about cost and usage of AWS tools",
	Run: func(cmd *cobra.Command, args []string) {
		aws.InitCostExplorerProcess()
	},
}

func init() {
	rootCmd.AddCommand(costCommand)
}
