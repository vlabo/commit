package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"time"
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
		return "", nil
	}
	return strings.TrimSpace(out), nil
}

// UnstagedFiles returns a list of modified/untracked file paths from porcelain v2 output.
func UnstagedFiles(porcelain string) []string {
	var files []string
	for _, line := range strings.Split(porcelain, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "1 ") || strings.HasPrefix(line, "2 ") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				files = append(files, parts[len(parts)-1])
			}
		} else if strings.HasPrefix(line, "? ") {
			files = append(files, strings.TrimPrefix(line, "? "))
		}
	}
	return files
}

// StageAll runs `git add .` to stage all changes.
func StageAll() error {
	_, err := run("git", "add", ".")
	if err != nil {
		return fmt.Errorf("git add: %w", err)
	}
	return nil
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

// RunWithRetry runs a git command, retrying on ref-lock race errors such as
// "cannot lock ref 'HEAD'" caused by concurrent git processes or hooks.
// It retries up to attempts times with a short delay. The command string is
// re-executed each time so HEAD is re-resolved.
func RunWithRetry(attempts int, delay time.Duration, name string, args ...string) (string, error) {
	var lastErr error
	for i := 0; i < attempts; i++ {
		_, err := run(name, args...)
		if err == nil {
			return "", nil
		}
		lastErr = err
		if !isRefLockError(err) || i == attempts-1 {
			break
		}
		time.Sleep(delay)
	}
	return "", lastErr
}

func isRefLockError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "cannot lock ref") || strings.Contains(msg, "could not lock ref")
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
