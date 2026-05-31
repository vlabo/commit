package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// OpenWithStatusAndMessage opens the editor with git status, diff summary, and the generated message.
// The file is formatted like a git commit buffer for natural syntax highlighting.
func OpenWithStatusAndMessage(editorCmd, msg, status, diff string) (string, error) {
	// Create a unique temp directory to avoid collisions between concurrent runs,
	// then use the fixed filename COMMIT_EDITMSG for editor syntax highlighting.
	tmpDir, err := os.MkdirTemp("", "commit-gen-*")
	if err != nil {
		return "", fmt.Errorf("creating temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	tmpPath := filepath.Join(tmpDir, "COMMIT_EDITMSG")
	tmp, err := os.Create(tmpPath)
	if err != nil {
		return "", fmt.Errorf("creating temp file: %w", err)
	}

	// Build content like git's default editor buffer
	var content strings.Builder

	// Add the commit message FIRST (this is what the user edits)
	content.WriteString(msg)
	content.WriteString("\n\n")

	// Add header comment matching git's native format
	content.WriteString("# Please enter the commit message for your changes. Lines starting\n")
	content.WriteString("# with '#' will be ignored, and an empty message aborts the commit.\n")
	content.WriteString("#\n")

	// Parse status into sections
	parsed := parseGitStatus(status)

	// Add branch info if present
	if parsed.branch != "" {
		content.WriteString("# On branch ")
		content.WriteString(parsed.branch)
		content.WriteString("\n")
	}

	// Add staged changes
	if parsed.staged != "" {
		content.WriteString("# Changes to be committed:\n")
		content.WriteString(parsed.staged)
		content.WriteString("\n")
	}

	// Add unstaged changes
	if parsed.unstaged != "" {
		content.WriteString("# Changes not staged for commit:\n")
		content.WriteString(parsed.unstaged)
		content.WriteString("\n")
	}

	// Add untracked files
	if parsed.untracked != "" {
		content.WriteString("# Untracked files:\n")
		content.WriteString(parsed.untracked)
		content.WriteString("\n")
	}

	if _, err := tmp.WriteString(content.String()); err != nil {
		tmp.Close()
		return "", fmt.Errorf("writing temp file: %w", err)
	}
	tmp.Close()

	if err := openEditor(editorCmd, tmpPath); err != nil {
		return "", err
	}

	result, err := os.ReadFile(tmpPath)
	if err != nil {
		return "", fmt.Errorf("reading edited file: %w", err)
	}

	return stripGitComments(string(result)), nil
}

// statusSections holds parsed git status sections
type statusSections struct {
	branch    string
	staged    string
	unstaged  string
	untracked string
}

// porcelainStatus is one entry from git status --porcelain=v2
type porcelainStatus struct {
	code string // XY two-char status code
	path string // file path
}

// parseGitStatus parses porcelain v2 output (from `git status --porcelain=v2 --branch`).
// Format reference: https://git-scm.com/docs/git-status#_porcelain_format_version_2
func parseGitStatus(status string) statusSections {
	var result statusSections
	var staged, unstaged, untracked []porcelainStatus

	for _, line := range strings.Split(status, "\n") {
		if line == "" {
			continue
		}

		// Branch header lines: "# branch.head <ref>"
		if strings.HasPrefix(line, "# branch.head ") {
			result.branch = strings.TrimPrefix(line, "# branch.head ")
			continue
		}

		// Ordinary changed entries: "1 <XY> <sub> <mH> <mI> <mW> <hH> <hI> <path>"
		if strings.HasPrefix(line, "1 ") {
			fields := strings.Fields(line)
			if len(fields) >= 9 {
				code := fields[1]
				path := fields[8]
				// First char of XY = index (staged), second = working tree (unstaged)
				if code[0] != '.' {
					staged = append(staged, porcelainStatus{string(code[0]), path})
				}
				if code[1] != '.' {
					unstaged = append(unstaged, porcelainStatus{string(code[1]), path})
				}
			}
			continue
		}

		// Renamed/copied entries: "2 <XY> <sub> ... <path>\t<origPath>"
		if strings.HasPrefix(line, "2 ") {
			fields := strings.Fields(line)
			if len(fields) >= 10 {
				code := fields[1]
				// path and origPath may be separated by tab; fields[9] is path, rest is origPath
				path := fields[9]
				if code[0] != '.' {
					staged = append(staged, porcelainStatus{string(code[0]), path})
				}
				if code[1] != '.' {
					unstaged = append(unstaged, porcelainStatus{string(code[1]), path})
				}
			}
			continue
		}

		// Unmerged entries: "u <XY> <sub> <m1> <m2> <m3> <mW> <h1> <h2> <h3> <path>"
		if strings.HasPrefix(line, "u ") {
			fields := strings.Fields(line)
			if len(fields) >= 11 {
				staged = append(staged, porcelainStatus{"U", fields[10]})
			}
			continue
		}

		// Untracked files: "? <path>"
		if strings.HasPrefix(line, "? ") {
			path := line[2:]
			untracked = append(untracked, porcelainStatus{"?", path})
			continue
		}
	}

	result.staged = formatPorcelainEntries(staged)
	result.unstaged = formatPorcelainEntries(unstaged)
	result.untracked = formatPorcelainEntries(untracked)

	return result
}

// porcelainLabel maps a single porcelain XY character to a human-readable label.
func porcelainLabel(c string) string {
	switch c {
	case "M":
		return "modified"
	case "A":
		return "new file"
	case "D":
		return "deleted"
	case "R":
		return "renamed"
	case "C":
		return "copied"
	case "T":
		return "typechange"
	case "U":
		return "unmerged"
	case "?":
		return "untracked"
	default:
		return c
	}
}

func formatPorcelainEntries(entries []porcelainStatus) string {
	if len(entries) == 0 {
		return ""
	}
	var b strings.Builder
	for i, e := range entries {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString("# \t")
		b.WriteString(porcelainLabel(e.code))
		b.WriteString(":   ")
		b.WriteString(e.path)
	}
	return b.String()
}

// stripGitComments removes lines starting with '#' and extracts the commit message.
func stripGitComments(s string) string {
	var kept []string

	for _, line := range strings.Split(s, "\n") {
		trimmed := strings.TrimSpace(line)

		// Skip comment lines
		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		kept = append(kept, line)
	}

	// Trim trailing blank lines
	result := strings.TrimRight(strings.Join(kept, "\n"), "\n ")
	return result
}

func openEditor(editorCmd, path string) error {
	// Allow multi-word editor commands like "code --wait"
	parts := strings.Fields(editorCmd)
	if len(parts) == 0 {
		return fmt.Errorf("editor command is empty")
	}

	// On Windows, look for the executable with .exe if not found as-is
	name := parts[0]
	if runtime.GOOS == "windows" {
		if _, err := exec.LookPath(name); err != nil {
			if _, err2 := exec.LookPath(name + ".exe"); err2 == nil {
				name = name + ".exe"
			}
		}
	}

	args := append(parts[1:], path)
	cmd := exec.Command(name, args...)

	// Connect stdin/stdout/stderr so terminal editors (helix, vim, etc.)
	// get full control of the terminal.
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("editor %q exited with error: %w", editorCmd, err)
	}
	return nil
}


