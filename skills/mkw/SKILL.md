---
name: mkw
description: Create or extend a mani-based meta workspace with the `mkw` CLI. Use when the user asks to create, scaffold or start a meta repo, meta workspace or workspace that groups several Git repositories, or to add a child repo to one (a directory with mani.yaml and an AGENTS.md that says it holds no application code).
---

# mkw

`mkw` creates a meta workspace: a small Git repo that lists child repos in `mani.yaml` and carries shared docs. It holds **no application code**. Each child stays an independent Git repo, cloned into a subdirectory and ignored by the meta repo.

Use it when the user wants one place that groups several repos. Do not use it for a single repo or a monorepo.

## Create a workspace

`mkw [flags] [name]` creates `./<name>`. Unanswered questions are asked interactively: name, GitHub org/user (default `71zone`), one-line purpose, child repos (`<repo> [tag,tag]`, optional), Obsidian vault (optional).

Prefer the non-interactive form. Ask the user for the missing values first, then run:

```sh
mkw --yes --org acme --purpose "Acme platform" --repo api:backend,go --repo web:web --vault none acme-workspace
```

| Flag | Meaning |
| :--- | :--- |
| `--yes` | never prompt; the name argument is required |
| `--org` | GitHub org/user for repo URLs |
| `--purpose` | one-line purpose |
| `--repo name[:tag,tag]` | child repo, repeatable |
| `--vault <name\|path\|none>` | Obsidian vault for notes; an unknown vault is an error |
| `--no-git` | skip `git init` |

An existing `./<name>` is refused. Without `--no-git`, `mkw` runs `git init` and sets `origin` to `git@github.com:<org>/<name>.git`.

## What it creates

- `mani.yaml`: the children, plus status and pull tasks
- `.gitignore`: ignores each child directory
- `AGENTS.md`: concept guide, doc locations and commit rules for agents
- `README.md`
- `docs/index.md`
- with a vault: a `<name>/` folder in that vault

## After creation

- Children are not cloned. Run `mani sync` in the workspace (needs `mani`) to clone them.
- Read the generated `AGENTS.md` and follow it. It overrides this skill for that workspace.

## Add a child repo later

Follow the "Add a child repository" section of the workspace `AGENTS.md`:

1. Add the project to `mani.yaml` under `projects:` (path, url, tags).
2. Add `/<repo>/` to `.gitignore`.
3. Run `mani sync --projects <repo>`.
4. Update the child tables in `AGENTS.md` and `README.md`.

## Rules

- The meta workspace holds only `mani.yaml`, `.gitignore` and docs. Put application code in the child repos and commit it there.
- Never commit child directories or secrets.
- Stage explicit paths. Never `git add -A`.
