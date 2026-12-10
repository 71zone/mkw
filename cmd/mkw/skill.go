package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/71zone/mkw/skills"
)

// skillDirs maps a --to shortcut to the directory that holds that agent's skills.
var skillDirs = map[string]string{
	"omp":    "~/.omp/agent/skills",
	"claude": "~/.claude/skills",
}

func cmdSkill(args []string, stdout io.Writer) error {
	const usage = "usage: mkw skill install [--to omp|claude|DIR] | print"
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "print":
		_, err := io.WriteString(stdout, skills.MKW)
		return err
	case "install":
		fs := flag.NewFlagSet("skill install", flag.ContinueOnError)
		fs.SetOutput(stdout)
		to := fs.String("to", "omp", "omp, claude, or a skills directory")
		if err := fs.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return err
		}
		if fs.NArg() > 0 {
			return errors.New(usage)
		}
		dir := *to
		if d, ok := skillDirs[dir]; ok {
			dir = d
		}
		p, err := installSkill(expandHome(dir))
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, "installed", p)
		return nil
	}
	return fmt.Errorf("unknown skill subcommand %q; %s", args[0], usage)
}

// installSkill writes <skillsDir>/mkw/SKILL.md and returns its path.
func installSkill(skillsDir string) (string, error) {
	d := filepath.Join(skillsDir, "mkw")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(d, "SKILL.md")
	return p, os.WriteFile(p, []byte(skills.MKW), 0o644)
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, strings.TrimPrefix(p, "~"))
		}
	}
	return p
}
