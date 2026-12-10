// Command mkw creates a mani-based meta workspace.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/71zone/mkw/internal/scaffold"
	"github.com/71zone/mkw/internal/vault"
	"github.com/71zone/mkw/internal/wizard"
)

type repoFlag []scaffold.Repo

func (r *repoFlag) String() string { return "" }
func (r *repoFlag) Set(v string) error {
	repo, err := scaffold.ParseRepo(v)
	if err != nil {
		return err
	}
	*r = append(*r, repo)
	return nil
}

func main() {
	args := os.Args[1:]
	if err := run(args, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "mkw:", err)
		os.Exit(1)
	}
	if wantsHint(args) {
		if n := updateNotice(time.Now()); n != "" {
			fmt.Fprintln(os.Stderr, n)
		}
	}
}

func isTTY(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// wantsHint reports whether the daily update hint may print: only for an
// interactive workspace run, never for subcommands, --yes, or piped output.
func wantsHint(args []string) bool {
	if len(args) > 0 {
		switch args[0] {
		case "update", "version", "skill", "--version":
			return false
		}
	}
	for _, a := range args {
		if a == "--yes" || a == "-yes" || a == "--yes=true" || a == "-yes=true" {
			return false
		}
	}
	return isTTY(os.Stdin) && isTTY(os.Stdout) && isTTY(os.Stderr)
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "skill":
			return cmdSkill(args[1:], stdout)
		case "update":
			return cmdUpdate(args[1:], stdout)
		case "version", "--version":
			fmt.Fprintln(stdout, "mkw", version)
			return nil
		}
	}
	fs := flag.NewFlagSet("mkw", flag.ContinueOnError)
	fs.SetOutput(stdout)
	fs.Usage = func() {
		fmt.Fprint(stdout, `Usage: mkw [flags] [name]
       mkw skill install [--to omp|claude|DIR] | print
       mkw update [--check]
       mkw version

Create a meta workspace (mani.yaml, AGENTS.md, README.md, docs/) in ./<name>.
Questions not answered by flags are asked interactively.

Flags:
`)
		fs.PrintDefaults()
	}
	var (
		org     = fs.String("org", "71zone", "GitHub org/user for repo URLs")
		purpose = fs.String("purpose", "Meta-repository that groups related repositories.", "one-line purpose")
		vkey    = fs.String("vault", "", "Obsidian vault name or path, or \"none\"")
		noGit   = fs.Bool("no-git", false, "skip git init")
		yes     = fs.Bool("yes", false, "non-interactive: never prompt, use defaults")
		repos   repoFlag
	)
	fs.Var(&repos, "repo", "child repo as name[:tag,tag] (repeatable)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	spec := scaffold.Spec{Name: fs.Arg(0), Org: *org, Purpose: *purpose, Repos: repos}
	prov := wizard.Provided{Name: spec.Name != "", Org: set["org"], Purpose: set["purpose"], Repos: set["repo"], Vault: set["vault"]}

	cfg, err := vault.ConfigPath()
	if err != nil {
		return err
	}
	vaults, err := vault.Scan(cfg)
	if err != nil {
		return err
	}
	if prov.Vault && *vkey != "none" {
		v, ok := vault.Find(vaults, *vkey)
		if !ok {
			return fmt.Errorf("vault %q not found in %s", *vkey, cfg)
		}
		spec.VaultName, spec.VaultPath = v.Name, v.Path
	}

	w := wizard.New(stdin, stdout)
	if *yes {
		if spec.Name == "" {
			return errors.New("name required with --yes")
		}
	} else if err := w.Fill(&spec, prov, vaults); err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	dir, err := scaffold.Create(cwd, spec, !*noGit)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, "Created", dir)

	if !*yes && len(spec.Repos) > 0 && w.Confirm("Run 'mani sync' to clone children now?") {
		cmd := exec.Command("mani", "sync")
		cmd.Dir, cmd.Stdout, cmd.Stderr = dir, stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("mani sync: %s", strings.TrimSpace(err.Error()))
		}
	}
	return nil
}
