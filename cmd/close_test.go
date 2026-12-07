package cmd

import (
	"errors"
	"testing"
)

func TestCloseCommand(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		viewErr   error
		closeErr  error
		wantErr   string
		wantCalls []string
	}{
		{
			name:      "closes the specified Dependabot PR",
			args:      []string{"close", "42"},
			wantCalls: []string{"OpenDependabotPR 42", "Close 42"},
		},
		{
			name:    "requires a PR number",
			args:    []string{"close"},
			wantErr: "accepts 1 arg(s), received 0",
		},
		{
			name:      "rejects a PR outside Dependabot scope",
			args:      []string{"close", "42"},
			viewErr:   errors.New("pull request #42 is not a Dependabot pull request"),
			wantErr:   "pull request #42 is not a Dependabot pull request",
			wantCalls: []string{"OpenDependabotPR 42"},
		},
		{
			name:      "reports a failed close",
			args:      []string{"close", "42"},
			closeErr:  errors.New("permission denied"),
			wantErr:   "failed to close PR #42: permission denied",
			wantCalls: []string{"OpenDependabotPR 42", "Close 42"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newFakeClient(t)
			client.viewErr = tt.viewErr
			client.closeErr = map[int]error{42: tt.closeErr}

			got := runCommand(t, tt.args...)
			if tt.wantErr == "" {
				assertOutput(t, got, "PR #42 closed.\n", "")
			} else {
				assertCommandError(t, got, tt.wantErr)
			}
			client.assertCalls(t, tt.wantCalls)
		})
	}
}
