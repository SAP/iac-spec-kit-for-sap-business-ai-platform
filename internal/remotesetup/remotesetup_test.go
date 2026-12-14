package remotesetup_test

import (
	"testing"

	"github.com/SAP/btp-iac-spec-kit/internal/remotesetup"
)

func TestValidBranchName(t *testing.T) {
	for _, tc := range []struct {
		name    string
		wantErr bool
	}{
		{"main", false},
		{"feature/iac-setup", false},
		{"", true},
		{"feature..setup", true},
	} {
		if err := remotesetup.ValidBranchName(tc.name); (err != nil) != tc.wantErr {
			t.Errorf("ValidBranchName(%q) error = %v, wantErr %v", tc.name, err, tc.wantErr)
		}
	}
}
