package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

const version = "0.1.0"

func main() {
	if err := runApp(); err != nil {

		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}

func runApp() error {
	var (
		flagInit    = flag.Bool("init", false, "write a starter config to ~/.config/commit-gen/config.json")
		flagVersion = flag.Bool("version", false, "print version and exit")
		flagDry     = flag.Bool("dry-run", false, "print the generated message without opening an editor")
		flagEditor  = flag.String("editor", "", "override the editor command (e.g. \"code --wait\")")
		flagNoEdit  = flag.Bool("no-edit", false, "skip the editor and print the message only")
		flagPrint   = flag.Bool("print", false, "print only the commit message to stdout (no prompts, no status)")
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

	cfg, err := Load()
	if err != nil {
		return err
	}
	if *flagEditor != "" {
		cfg.Editor = *flagEditor
	}

	if !IsRepo() {
		return fmt.Errorf("not inside a git repository")
	}

	var statusHuman string
	var statusPorcelain string

	if !*flagPrint {
		fmt.Fprintln(os.Stderr, "\nGit status:")
		statusHuman, err = GitStatus()
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, statusHuman)
	}

	statusPorcelain, err = GitStatusPorcelain()
	if err != nil {
		return err
	}

	diff, err := StagedDiff(cfg.MaxDiffLines)
	if err != nil {
		files := UnstagedFiles(statusPorcelain)
		if len(files) == 0 {
			return err
		}
		if *flagPrint {
			if err := StageAll(); err != nil {
				return err
			}
		} else {
			fmt.Fprintln(os.Stderr, "No staged changes found. Unstaged files:")
			for _, f := range files {
				fmt.Fprintf(os.Stderr, "  %s\n", f)
			}
			fmt.Fprint(os.Stderr, "\nStage all changes? [Y/n] ")
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer == "n" || answer == "no" {
				return fmt.Errorf("no staged changes — aborting")
			}
			if err := StageAll(); err != nil {
				return err
			}
			fmt.Fprintln(os.Stderr, "Staged all changes.")
		}
		diff, err = StagedDiff(cfg.MaxDiffLines)
		if err != nil {
			return err
		}
	}

	history, err := RecentCommits(cfg.HistoryCount)
	if err != nil && !*flagPrint {
		fmt.Fprintf(os.Stderr, "warning: could not fetch commit history: %s\n", err)
	}

	if !*flagPrint {
		fmt.Fprintln(os.Stderr, "Generating commit message...")
	}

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

	if *flagDry || *flagNoEdit || *flagPrint {
		fmt.Println(msg)
		return nil
	}

	fmt.Fprintf(os.Stderr, "Opening %s for review...\n", cfg.Editor)

	edited, err := OpenWithStatusAndMessage(cfg.Editor, msg, statusPorcelain, diff)
	if err != nil {
		return err
	}

	edited = strings.TrimSpace(edited)
	if edited == "" {
		return fmt.Errorf("commit message is empty — aborting")
	}

	fmt.Fprintf(os.Stderr, "\nCommit message:\n\n%s\n\n", edited)
	fmt.Fprint(os.Stderr, "Commit with this message? [Y/n] ")
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))
	if answer == "n" || answer == "no" {
		fmt.Fprintln(os.Stderr, "Aborted.")
		return nil
	}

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

	fmt.Fprintf(os.Stderr, "Running git commit with message...\n")
	_, err = RunWithRetry(3, 500*time.Millisecond, "git", "commit", "-F", tmp.Name())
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

  # Print only the message (no status, no prompts):
  commit-gen --print

  # Override editor for this run:
  commit-gen --editor "code --wait"

  # Write a starter config file:
  commit-gen --init
`)
}
