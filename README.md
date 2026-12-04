# mkw

`mkdir` for meta workspaces. An interactive wizard that creates a [mani](https://github.com/alajmo/mani)-based meta repository: a small Git repo that lists child repos in `mani.yaml` and carries shared docs, without holding their code.

```sh
./install.sh      # symlinks mkw into ~/.local/bin
mkw [name]
```

The wizard asks for:

1. workspace name (skipped if passed as an argument)
2. GitHub org/user (default `71zone`)
3. a one-line purpose
4. child repos, one per line as `<repo> [tag,tag]` (optional)
5. a default Obsidian vault, scanned from `obsidian.json` (optional)

It creates:

```text
<name>/
├── mani.yaml    # children + status/pull tasks
├── .gitignore   # ignores each child directory
├── AGENTS.md    # concept guide, doc locations, commit rules for coding agents
├── README.md
└── docs/index.md
```

plus a `<name>/` folder in the chosen vault, and runs `git init` with `origin` set to `git@github.com:<org>/<name>.git`. With no children, the docs explain how to add the first one.

Requires `bash`, `jq` (vault scan), and `mani` (`brew install mani`).
