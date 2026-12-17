package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	codex := flag.String("codex", filepath.Join(home, ".codex/sessions"), "Codex directory or file, empty disables")
	kimi := flag.String("kimi", filepath.Join(home, ".kimi-code/sessions"), "Kimi sessions directory or wire.jsonl, empty disables")
	grok := flag.String("grok", filepath.Join(home, ".grok/agent-host/sessions"), "Grok Build directory or usage.json, empty disables")
	claude := flag.String("claude", filepath.Join(home, ".claude/projects"), "Claude Code directory or JSONL file, empty disables")
	details := flag.Bool("jsonl", false, "emit one record or session per line")
	bySession := flag.Bool("by-session", false, "group usage by source and session")
	tui := flag.Bool("tui", false, "browse session metrics interactively")
	flag.Parse()
	if *tui && *details {
		return fmt.Errorf("-tui and -jsonl cannot be combined")
	}
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	explicit := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	enc := json.NewEncoder(os.Stdout)
	c := collector{seen: map[string]bool{}}
	if *tui {
		c.periods = newPeriodReport(time.Now())
	}
	if *bySession || *tui {
		c.groups = make(map[sessionKey]*sessionSummary)
		c.rows = []*sessionSummary{}
	} else if *details {
		c.out = enc
	}
	for _, item := range []struct{ name, path string }{{"codex", *codex}, {"kimi", *kimi}, {"grok", *grok}, {"claude", *claude}} {
		if item.path == "" {
			continue
		}
		if _, err := os.Stat(item.path); os.IsNotExist(err) && !explicit[item.name] {
			continue
		}
		if err := c.walk(item.name, item.path); err != nil {
			return err
		}
	}
	if *bySession || *tui {
		c.finish()
		if *tui {
			return browse(c.rows, c.periods)
		}
		if !*details {
			return enc.Encode(c.rows)
		}
		for _, row := range c.rows {
			if err := enc.Encode(row); err != nil {
				return err
			}
		}
		return nil
	}
	if !*details {
		return enc.Encode(c.summary)
	}
	if c.summary.Skipped > 0 {
		fmt.Fprintln(os.Stderr, "invalid lines:", c.summary.Skipped)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
