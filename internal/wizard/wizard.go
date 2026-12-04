// Package wizard asks the questions that flags did not answer.
package wizard

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/71zone/mkw/internal/scaffold"
	"github.com/71zone/mkw/internal/vault"
)

// Provided marks the Spec fields already set by flags or arguments.
type Provided struct {
	Name, Org, Purpose, Repos, Vault bool
}

// Wizard reads answers from In and prompts on Out.
type Wizard struct {
	in  *bufio.Reader
	out io.Writer
}

func New(in io.Reader, out io.Writer) *Wizard {
	return &Wizard{in: bufio.NewReader(in), out: out}
}

// ask prints a prompt and returns the trimmed answer, or def when empty or at EOF.
func (w *Wizard) ask(prompt, def string) string {
	if def != "" {
		fmt.Fprintf(w.out, "%s [%s]: ", prompt, def)
	} else {
		fmt.Fprintf(w.out, "%s: ", prompt)
	}
	line, _ := w.in.ReadString('\n')
	if line = strings.TrimSpace(line); line != "" {
		return line
	}
	return def
}

// Fill asks for every field not marked in p.
func (w *Wizard) Fill(s *scaffold.Spec, p Provided, vaults []vault.Vault) error {
	if !p.Name {
		s.Name = w.ask("Workspace name (e.g. acme-workspace)", "")
	}
	if !p.Org {
		s.Org = w.ask("GitHub org/user", s.Org)
	}
	if !p.Purpose {
		s.Purpose = w.ask("One-line purpose of this workspace", s.Purpose)
	}
	if !p.Repos {
		fmt.Fprintln(w.out, "Child repos, one per line as: <repo> [tag,tag]   (blank line to finish, or skip to add later)")
		for {
			line := w.ask("  repo", "")
			if line == "" {
				break
			}
			r, err := scaffold.ParseRepo(line)
			if err != nil {
				fmt.Fprintln(w.out, "  ", err)
				continue
			}
			s.Repos = append(s.Repos, r)
		}
	}
	if !p.Vault && len(vaults) > 0 {
		def := 0
		fmt.Fprintln(w.out, "Obsidian vaults found:")
		for i, v := range vaults {
			fmt.Fprintf(w.out, "  %d) %s\n", i+1, v.Name)
			if v.Open {
				def = i + 1
			}
		}
		fmt.Fprintln(w.out, "  0) none")
		n, err := strconv.Atoi(w.ask("Default vault for this workspace's notes", strconv.Itoa(def)))
		if err == nil && n >= 1 && n <= len(vaults) {
			s.VaultName, s.VaultPath = vaults[n-1].Name, vaults[n-1].Path
		}
	}
	return nil
}

// Confirm asks a yes/no question that defaults to no.
func (w *Wizard) Confirm(prompt string) bool {
	return strings.HasPrefix(strings.ToLower(w.ask(prompt+" (y/N)", "n")), "y")
}
