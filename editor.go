package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// OpenWithMessage writes msg to a temp file, opens the editor, and returns
// the (possibly edited) content. The temp file is cleaned up automatically.
func OpenWithMessage(editorCmd, msg string) (string, error) {
	// Write the message to a temp file with a .txt extension so editors
	// apply syntax highlighting / git commit conventions if configured.
	tmp, err := os.CreateTemp("", "commit-gen-*.txt")
	if err != nil {
		return "", fmt.Errorf("creating temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

	comment := buildCommentHeader()
	content := msg + "\n" + comment

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return "", fmt.Errorf("writing temp file: %w", err)
	}
	tmp.Close()

	if err := openEditor(editorCmd, tmp.Name()); err != nil {
		return "", err
	}

	result, err := os.ReadFile(tmp.Name())
	if err != nil {
		return "", fmt.Errorf("reading edited file: %w", err)
	}

	return stripComments(string(result)), nil
}

// OpenWithStatusAndMessage opens the editor with git status, diff summary, and the generated message.
// The file is formatted like a git commit buffer for natural syntax highlighting.
func OpenWithStatusAndMessage(editorCmd, msg, status, diff string) (string, error) {
	// Create file named COMMIT_EDITMSG for git compatibility
	tmp, err := os.CreateTemp("", "COMMIT_EDITMSG")
	if err != nil {
		return "", fmt.Errorf("creating temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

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

	if err := openEditor(editorCmd, tmp.Name()); err != nil {
		return "", err
	}

	// Print confirmation
	fmt.Println("✓ Editor closed. Processing your changes...")

	result, err := os.ReadFile(tmp.Name())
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

// parseGitStatus splits the status output into sections
func parseGitStatus(status string) statusSections {
	var result statusSections
	lines := strings.Split(status, "\n")

	var currentSection string
	var branch string
	var staged, unstaged, untracked strings.Builder

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Check for section headers (plain git status output, no '#' prefix)
		if strings.HasPrefix(trimmed, "On branch ") {
			branch = strings.TrimPrefix(trimmed, "On branch ")
			currentSection = ""
			continue
		}

		if strings.HasPrefix(trimmed, "Changes to be committed:") {
			currentSection = "staged"
			continue
		}

		if strings.HasPrefix(trimmed, "Changes not staged for commit:") {
			currentSection = "unstaged"
			continue
		}

		if strings.HasPrefix(trimmed, "Untracked files:") {
			currentSection = "untracked"
			continue
		}

		// Skip git's own hint lines like "(use "git add"...)"
		if strings.HasPrefix(trimmed, "(use \"git") {
			continue
		}

		// Add line to appropriate section
		switch currentSection {
		case "staged":
			if staged.Len() > 0 {
				staged.WriteString("\n")
			}
			staged.WriteString("# ")
			staged.WriteString(line)
		case "unstaged":
			if unstaged.Len() > 0 {
				unstaged.WriteString("\n")
			}
			unstaged.WriteString("# ")
			unstaged.WriteString(line)
		case "untracked":
			if untracked.Len() > 0 {
				untracked.WriteString("\n")
			}
			untracked.WriteString("# ")
			untracked.WriteString(line)
		}
	}

	result.branch = branch
	result.staged = staged.String()
	result.unstaged = unstaged.String()
	result.untracked = untracked.String()

	return result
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

func buildCommentHeader() string {
	lines := []string{
		"",
		"# ------------------------------------",
		"# Generated by commit-gen.",
		"# Edit the message above, then save and close the editor.",
		"# Lines starting with '#' are ignored.",
		"# An empty message aborts the commit.",
		"# ------------------------------------",
	}
	return strings.Join(lines, "\n")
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

func stripComments(s string) string {
	var kept []string
	for _, line := range strings.Split(s, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "#") {
			kept = append(kept, line)
		}
	}
	// Trim trailing blank lines
	result := strings.TrimRight(strings.Join(kept, "\n"), "\n ")
	return result
}

// stripMarkdownSections extracts just the commit message from the markdown file.
// It removes the git status and diff sections, keeping only the message part.
func stripMarkdownSections(s string) string {
	// Split into lines
	lines := strings.Split(s, "\n")

	// Find the "## Commit Message" section
	var startIdx int = -1
	for i, line := range lines {
		if strings.TrimSpace(line) == "## Commit Message" {
			startIdx = i + 1
			break
		}
	}

	if startIdx == -1 || startIdx >= len(lines) {
		// If we can't find the marker, fall back to stripComments
		return stripComments(s)
	}

	// Skip any blank lines after the header
	for startIdx < len(lines) && strings.TrimSpace(lines[startIdx]) == "" {
		startIdx++
	}

	// Collect lines until we hit the comment section or another section header
	var kept []string
	for i := startIdx; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		// Stop at comment lines (starting with #) or section headers (starting with ##)
		if strings.HasPrefix(trimmed, "##") {
			// This is a section header
			break
		}
		if strings.HasPrefix(trimmed, "#") {
			// This is a comment line
			break
		}
		kept = append(kept, line)
	}

	// Trim trailing blank lines
	result := strings.TrimRight(strings.Join(kept, "\n"), "\n ")
	return result
}
