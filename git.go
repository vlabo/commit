package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// StagedDiff returns the diff of staged (cached) changes.
func StagedDiff(maxLines int) (string, error) {
	out, err := run("git", "diff", "--cached", "--no-color")
	if err != nil {
		return "", fmt.Errorf("git diff: %w", err)
	}
	if strings.TrimSpace(out) == "" {
		return "", fmt.Errorf("no staged changes found — did you run `git add`?")
	}
	return truncateLines(out, maxLines), nil
}

// GitStatus returns human-readable git status for display.
func GitStatus() (string, error) {
	out, err := run("git", "status")
	if err != nil {
		return "", fmt.Errorf("git status: %w", err)
	}
	return out, nil
}

// GitStatusPorcelain returns the locale-independent, machine-parseable
// porcelain v2 status output with branch info.
func GitStatusPorcelain() (string, error) {
	out, err := run("git", "status", "--porcelain=v2", "--branch")
	if err != nil {
		return "", fmt.Errorf("git status: %w", err)
	}
	return out, nil
}

// RecentCommits returns the last n commit messages for style reference.
func RecentCommits(n int) (string, error) {
	out, err := run("git", "log", fmt.Sprintf("--max-count=%d", n), "--pretty=format:%s")
	if err != nil {
		// Not a fatal error — might be a fresh repo with no commits yet
		return "", nil
	}
	return strings.TrimSpace(out), nil
}

// IsRepo checks that we're inside a git repository.
func IsRepo() bool {
	_, err := run("git", "rev-parse", "--git-dir")
	return err == nil
}

func run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s", msg)
	}
	return stdout.String(), nil
}

func truncateLines(s string, max int) string {
	if max <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= max {
		return s
	}
	truncated := lines[:max]
	truncated = append(truncated, fmt.Sprintf("\n... (diff truncated at %d lines)", max))
	return strings.Join(truncated, "\n")
}
