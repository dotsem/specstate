package find

import (
	"context"
	"net/url"
	"os/exec"
	"strings"
)

// RepoURL is the web address of the origin remote of the repository holding dir.
// It is empty when there is no git, no origin, or the remote is not on GitHub.
func RepoURL(dir string) string {
	cmd := exec.CommandContext(context.Background(), "git", "remote", "get-url", "origin")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "" // links are optional, the table works without them
	}
	return webURL(string(out))
}

// webURL turns a git remote into the repository's https address.
func webURL(remote string) string {
	remote = strings.TrimSpace(remote)
	// scp style (git@host:path) is not a URL until rewritten
	if host, path, ok := strings.Cut(remote, ":"); ok && !strings.Contains(remote, "://") {
		remote = "ssh://" + host + "/" + path
	}
	u, err := url.Parse(remote)
	// shortcut: GitHub only, add other hosts' pull request paths when a repo needs them
	if err != nil || u.Hostname() != "github.com" {
		return ""
	}
	return "https://github.com" + strings.TrimSuffix(u.Path, ".git")
}
