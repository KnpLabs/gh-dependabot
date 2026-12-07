package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var closeCmd = &cobra.Command{
	Use:          "close <number>",
	Short:        "Close an open Dependabot pull request",
	Example:      "  gh dependabot close 42",
	Args:         cobra.ExactArgs(1),
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		numbers, err := parsePRNumbers(args)
		if err != nil {
			return err
		}
		number := numbers[0]
		client, err := newClient()
		if err != nil {
			return err
		}
		if _, err := client.OpenDependabotPR(number); err != nil {
			return err
		}
		if err := client.Close(number); err != nil {
			return fmt.Errorf("failed to close PR #%d: %w", number, err)
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "PR #%d closed.\n", number)
		return err
	},
}

func init() {
	rootCmd.AddCommand(closeCmd)
}
