package projectname_test

import (
	"testing"

	"github.com/SAP/btp-iac-spec-kit/internal/projectname"
)

func TestFromURL(t *testing.T) {
	cases := []struct {
		url     string
		want    string
		wantErr bool
	}{
		{"https://github.com/org/my-project.git", "my-project", false},
		{"https://github.com/org/my-project", "my-project", false},
		{"git@github.com:org/my-project.git", "my-project", false},
		{"git@github.com:org/my-project", "my-project", false},
		{"https://github.com/org/repo/", "repo", false},
		{"https://github.com/org/repo.git/", "repo", false},
		{"/", "", true},
	}
	for _, tc := range cases {
		got, err := projectname.FromURL(tc.url)
		if (err != nil) != tc.wantErr {
			t.Errorf("FromURL(%q) error = %v, wantErr %v", tc.url, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("FromURL(%q) = %q, want %q", tc.url, got, tc.want)
		}
	}
}

func TestValid(t *testing.T) {
	cases := []struct {
		name    string
		wantErr bool
	}{
		{"my-project", false},
		{"my_project", false},
		{"", false}, // empty allowed — callers validate emptiness separately
		{".hidden", true},
		{"path/sep", true},
		{`back\slash`, true},
	}
	for _, tc := range cases {
		if err := projectname.Valid(tc.name); (err != nil) != tc.wantErr {
			t.Errorf("Valid(%q) error = %v, wantErr %v", tc.name, err, tc.wantErr)
		}
	}
}
