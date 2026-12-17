package sharing

import "testing"

func TestDownloadPolicyPermits(t *testing.T) {
	tests := []struct {
		policy       DownloadPolicy
		isOwner      bool
		downloadable bool
		want         bool
	}{
		{DownloadForbidden, true, false, true},
		{DownloadForbidden, false, true, false},
		{DownloadAllowed, false, false, true},
		{DownloadOwnerChoice, false, true, true},
		{DownloadOwnerChoice, false, false, false},
		{DownloadOwnerChoice, true, false, true},
	}
	for _, tt := range tests {
		if got := tt.policy.Permits(tt.isOwner, tt.downloadable); got != tt.want {
			t.Errorf("%s.Permits(owner=%v, downloadable=%v) = %v, want %v", tt.policy, tt.isOwner, tt.downloadable, got, tt.want)
		}
	}
}
