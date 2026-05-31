package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

const version = "0.1.0"

func main() {
	if err := runApp(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}

func runApp() error {
	// --- Flags ---
	var (
		flagInit    = flag.Bool("init", false, "write a starter config to ~/.config/commit-gen/config.json")
		flagVersion = flag.Bool("version", false, "print version and exit")
		flagDry     = flag.Bool("dry-run", false, "print the generated message without opening an editor")
		flagEditor  = flag.String("editor", "", "override the editor command (e.g. \"code --wait\")")
		flagNoEdit  = flag.Bool("no-edit", false, "skip the editor and print the message only")
	)
	flag.Usage = usage
	flag.Parse()

	if *flagVersion {
		fmt.Println("commit-gen", version)
		return nil
	}

	if *flagInit {
		if err := WriteDefault(); err != nil {
			return fmt.Errorf("writing config: %w", err)
		}
		home, _ := os.UserHomeDir()
		fmt.Printf("Config written to %s/.config/commit-gen/config.json\n", home)
		fmt.Println("Edit it to set your model URL, API key and editor.")
		return nil
	}

	// --- Config ---
	cfg, err := Load()
	if err != nil {
		return err
	}
	if *flagEditor != "" {
		cfg.Editor = *flagEditor
	}

	// --- Git checks ---
	if !IsRepo() {
		return fmt.Errorf("not inside a git repository")
	}

	// Show git status before opening editor
	fmt.Fprintln(os.Stderr, "\nGit status:")
	statusHuman, err := GitStatus()
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, statusHuman)

	// Fetch porcelain status for reliable parsing
	statusPorcelain, err := GitStatusPorcelain()
	if err != nil {
		return err
	}

	// Show the diff with syntax highlighting in editor
	diff, err := StagedDiff(cfg.MaxDiffLines)
	if err != nil {
		return err
	}

	history, err := RecentCommits(cfg.HistoryCount)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not fetch commit history: %s\n", err)
	}

	// --- Generate ---
	fmt.Fprintln(os.Stderr, "Generating commit message...")

	system, user := Build(diff, history, cfg.Conventional)
	client := New(cfg.ModelURL, cfg.APIKey, cfg.Model)

	msg, err := client.Complete(system, user)
	if err != nil {
		return fmt.Errorf("AI generation failed: %w", err)
	}

	msg = strings.TrimSpace(msg)
	if msg == "" {
		return fmt.Errorf("model returned an empty message")
	}

	// --- Dry run / no-edit: just print ---
	if *flagDry || *flagNoEdit {
		fmt.Println(msg)
		return nil
	}

	// --- Open editor for review ---
	fmt.Fprintf(os.Stderr, "Opening %s for review...\n", cfg.Editor)

	edited, err := OpenWithStatusAndMessage(cfg.Editor, msg, statusPorcelain, diff)
	if err != nil {
		return err
	}

	edited = strings.TrimSpace(edited)
	if edited == "" {
		return fmt.Errorf("commit message is empty — aborting")
	}

	// --- Confirm ---
	fmt.Fprintf(os.Stderr, "\nCommit message:\n\n%s\n\n", edited)
	fmt.Fprint(os.Stderr, "Commit with this message? [y/N] ")
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))
	if answer != "y" && answer != "yes" {
		fmt.Fprintln(os.Stderr, "Aborted.")
		return nil
	}

	// Write the message to a temp file for git commit
	tmp, err := os.CreateTemp("", "commit-msg-*.txt")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(edited); err != nil {
		tmp.Close()
		return fmt.Errorf("writing temp file: %w", err)
	}
	tmp.Close()

	// Run git commit with the message file
	fmt.Fprintf(os.Stderr, "Running git commit with message...\n")
	_, err = run("git", "commit", "-F", tmp.Name())
	if err != nil {
		return fmt.Errorf("git commit failed: %w", err)
	}

	return nil
}

func usage() {
	fmt.Fprintf(os.Stderr, `commit-gen %s — AI-powered commit message generator

Usage:
  commit-gen [flags]

Flags:
`, version)
	flag.PrintDefaults()
	fmt.Fprintln(os.Stderr, `
Examples:
  # Generate, review in editor, then commit automatically:
  git add .
  commit-gen

  # Skip editor, commit with generated message:
  commit-gen --no-edit

  # Preview message without committing:
  commit-gen --dry-run

  # Override editor for this run:
  commit-gen --editor "code --wait"

  # Write a starter config file:
  commit-gen --init
`)
}
