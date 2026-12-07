package upgradereport

import "testing"

func TestResolveSyncSkip(t *testing.T) {
	tests := []struct {
		name       string
		report     Report
		wantSkip   bool
		wantReason string
	}{
		{
			name:     "restart required skips sync",
			report:   Report{Status: "succeeded", RestartRequired: true},
			wantSkip: true, wantReason: "restart-required",
		},
		{
			name:     "fatal upgrade failure skips sync",
			report:   Report{Status: "failed"},
			wantSkip: true, wantReason: "upgrade-failed",
		},
		{
			name:     "happy path runs sync",
			report:   Report{Status: "succeeded"},
			wantSkip: false, wantReason: "",
		},
		{
			name:     "manual self-tool fallback without replacement runs sync",
			report:   Report{Status: "skipped", ManualHint: "build manually"},
			wantSkip: false, wantReason: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			skip, reason := ResolveSyncSkip(tt.report)
			if skip != tt.wantSkip {
				t.Fatalf("ResolveSyncSkip() skip = %v, want %v", skip, tt.wantSkip)
			}
			if reason != tt.wantReason {
				t.Fatalf("ResolveSyncSkip() reason = %q, want %q", reason, tt.wantReason)
			}
		})
	}
}
