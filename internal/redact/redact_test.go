package redact_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/maximedrn/github-to-gitlab-mirror/internal/redact"
)

func TestMaskErrorMessageRedactsRepositoryFromURLQuery(test *testing.T) {
	var message string = redact.Error(errors.New(
		`request to https://gitlab.example/api/v4/projects?search=private-repo: 403 Forbidden`,
	))
	if strings.Contains(message, "private-repo") {
		test.Error("The error URL query disclosed the repository name")
	}
	if !strings.Contains(message, "403 Forbidden") {
		test.Error("The HTTP error status was lost")
	}
}

func TestTextMasksKnownRepositoryNames(test *testing.T) {
	const message string = "GitLab: private-project belongs to group%2Fsubgroup%2Fprivate-project. " +
		"Push to example-owner/private-project.git failed: pre-receive hook declined"
	var masked string = redact.Text(message, "example-owner/private-project", "group/subgroup")
	const want string = "GitLab: p***t belongs to g***p/s***p/p***t. " +
		"Push to e***r/p***t.git failed: pre-receive hook declined"
	if masked != want {
		test.Errorf("Masked log = %q, want %q", masked, want)
	}
}
