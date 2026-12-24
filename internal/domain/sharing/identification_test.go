package sharing

import "testing"

func TestIdentificationPolicyPermits(t *testing.T) {
	tests := []struct {
		policy                              IdentificationPolicy
		isAdmin, isOwner, othersMayIdentify bool
		want                                bool
	}{
		{IdentificationAdmin, true, false, false, true},
		{IdentificationAdmin, false, true, true, false},
		{IdentificationOwner, false, true, false, true},
		{IdentificationOwner, true, false, true, false},
		{IdentificationOwnerChoice, false, true, false, true},
		{IdentificationOwnerChoice, false, false, true, true},
		{IdentificationOwnerChoice, true, false, false, false},
		{IdentificationEveryone, false, false, false, true},
		{"unknown", true, true, true, false},
	}
	for _, tt := range tests {
		if got := tt.policy.Permits(tt.isAdmin, tt.isOwner, tt.othersMayIdentify); got != tt.want {
			t.Errorf("%s.Permits(admin=%v, owner=%v, others=%v) = %v, want %v", tt.policy, tt.isAdmin, tt.isOwner, tt.othersMayIdentify, got, tt.want)
		}
	}
}
