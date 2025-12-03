package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "urapi",
	Short: "Universal Resource API server",
	Long:  `A universal resource API that accepts anything and produces anything, powered by an LLM.`,
}

func Execute() error {
	return rootCmd.Execute()
}
