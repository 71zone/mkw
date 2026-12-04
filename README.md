# mkw

`mkdir` for meta workspaces. Creates a [mani](https://github.com/alajmo/mani)-based meta repository: a small Git repo that lists child repos in `mani.yaml` and carries shared docs, without holding their code. Written in Go, stdlib only, one binary with embedded templates.

## Install

```sh
make install              # builds and installs to ~/.local/bin/mkw
make install PREFIX=/usr/local
```

## Use

```sh
mkw [flags] [name]
```

Questions not answered by flags are asked interactively:

1. workspace name
2. GitHub org/user (default `71zone`)
3. one-line purpose
4. child repos, one per line as `<repo> [tag,tag]` (optional)
5. default Obsidian vault, scanned from `obsidian.json` (optional)

Non-interactive:

```sh
mkw --yes --org acme --purpose "Acme platform" --repo api:backend,go --repo web:web --vault NoteBook acme-workspace
```

| Flag | Meaning |
| :--- | :--- |
| `--org` | GitHub org/user for repo URLs |
| `--purpose` | one-line purpose |
| `--repo name[:tag,tag]` | child repo, repeatable |
| `--vault <name\|path\|none>` | Obsidian vault for notes |
| `--no-git` | skip `git init` |
| `--yes` | never prompt |

## Output

```text
<name>/
├── mani.yaml    # children + status/pull tasks
├── .gitignore   # ignores each child directory
├── AGENTS.md    # concept guide, doc locations, commit rules for coding agents
├── README.md
└── docs/index.md
```

Plus a `<name>/` folder in the chosen vault, and `git init` with `origin` set to `git@github.com:<org>/<name>.git`. With no children, the docs explain how to add the first one.

## Layout

```text
cmd/mkw/              flags and wiring
internal/scaffold/    Spec, templates (embedded), Render, Create
internal/vault/       Obsidian vault discovery
internal/wizard/      interactive prompts
```

Run `make test` for vet and tests. Needs `git`; `mani` only for the optional sync prompt.
