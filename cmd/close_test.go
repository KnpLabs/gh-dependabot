package cmd

import (
	"testing"

	"github.com/knplabs/gh-dependabot/internal/dependabot"
)

func TestCloseCommand(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		want      string
		wantCalls []string
	}{
		{
			name:      "closes all open Dependabot PRs without arguments",
			want:      "Closing PR #1...\nPR #1 closed.\nClosing PR #2...\nPR #2 closed.\nClosing PR #3...\nPR #3 closed.\n",
			wantCalls: []string{"ListOpenDependabotPRs", "Close 1", "Close 2", "Close 3"},
		},
		{
			name:      "closes one specified PR",
			args:      []string{"2"},
			want:      "Closing PR #2...\nPR #2 closed.\n",
			wantCalls: []string{"ListOpenDependabotPRs", "Close 2"},
		},
		{
			name:      "closes only matching PRs and deduplicates numbers",
			args:      []string{"1", "3", "1", "42"},
			want:      "Closing PR #1...\nPR #1 closed.\nClosing PR #3...\nPR #3 closed.\n",
			wantCalls: []string{"ListOpenDependabotPRs", "Close 1", "Close 3"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newFakeClient(t)
			client.prs = []dependabot.PullRequest{
				{Number: 1, Checks: dependabot.CheckFailing},
				{Number: 2, Mergeable: dependabot.Conflicting},
				{Number: 3},
			}

			got := runCommand(t, append([]string{"close"}, tt.args...)...)
			assertOutput(t, got, tt.want, "")
			client.assertCalls(t, tt.wantCalls)
		})
	}
}
