package cmd

import (
	"github.com/knplabs/gh-dependabot/internal/dependabot"
	"github.com/spf13/cobra"
)

var closeCmd = &cobra.Command{
	Use:   "close [pull request numbers...]",
	Short: "Close open Dependabot pull requests",
	Long: `Close open Dependabot pull requests. Pass PR numbers to target specific PRs.
With no PR numbers, this command closes every open Dependabot PR in the current repository.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		numbers, err := parsePRNumbers(args)
		if err != nil {
			return err
		}
		client, err := newClient()
		if err != nil {
			return err
		}
		return runOnEligiblePRs(cmd, client, numbers, bulkAction{
			selects:  func(dependabot.PullRequest) bool { return true },
			verb:     "close",
			progress: "Closing",
			done:     "closed",
			apply:    client.Close,
		})
	},
}

func init() {
	rootCmd.AddCommand(closeCmd)
}
