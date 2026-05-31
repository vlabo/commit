package main

import (
	"strings"
)

// Build assembles the system + user prompt for commit message generation.
func Build(diff, history string, conventional bool) (system, user string) {
	var sb strings.Builder

	sb.WriteString("You are an expert software engineer writing git commit messages.\n")
	sb.WriteString("Rules:\n")
	sb.WriteString("- Write a single commit message, nothing else. No explanation, no markdown, no quotes.\n")
	sb.WriteString("- Keep the subject line under 72 characters.\n")
	sb.WriteString("- Use imperative mood (\"Add\", \"Fix\", \"Refactor\", not \"Added\" or \"Adds\").\n")
	if conventional {
		sb.WriteString("- Use Conventional Commits format: <type>(<scope>): <description>\n")
		sb.WriteString("  Valid types: feat, fix, docs, style, refactor, test, chore, perf, ci\n")
		sb.WriteString("  The scope is optional.\n")
	}
	sb.WriteString("- If the change is non-trivial, add a blank line followed by a short body (2-3 sentences max).\n")
	sb.WriteString("- Match the tone and style of the commit history provided.\n")

	system = sb.String()

	var ub strings.Builder
	if history != "" {
		ub.WriteString("Recent commit history for style reference:\n")
		ub.WriteString("```\n")
		ub.WriteString(history)
		ub.WriteString("\n```\n\n")
	}
	ub.WriteString("Staged diff:\n")
	ub.WriteString("```diff\n")
	ub.WriteString(diff)
	ub.WriteString("\n```\n\n")
	ub.WriteString("Write the commit message:")

	user = ub.String()
	return
}
