# mkw

`mkdir` for meta workspaces. Creates a [mani](https://github.com/alajmo/mani)-based meta repository: a small Git repo that lists child repos in `mani.yaml` and carries shared docs, without holding their code. Written in Go, stdlib only, one binary with embedded templates.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/71zone/mkw/main/install.sh | sh
```

The script downloads the prebuilt binary for your OS and CPU (macOS or Linux, amd64 or arm64) from the latest GitHub release, verifies its SHA-256 checksum, and installs it to `~/.local/bin/mkw`. It prints a PATH hint if that directory is not on your PATH.

| Variable | Meaning | Default |
| :--- | :--- | :--- |
| `PREFIX` | install to `$PREFIX/bin` | `$HOME/.local` |
| `MKW_VERSION` | release tag, e.g. `v0.1.0` | latest |
| `MKW_REPO` | GitHub `owner/repo` | `71zone/mkw` |
| `MKW_BASE_URL` | override the download URL (mirror) | GitHub releases |

Other ways:

```sh
go install github.com/71zone/mkw/cmd/mkw@latest   # needs Go
make install                                        # from a clone; builds from source
```

## Release

Push a tag (`git tag v0.1.0 && git push --tags`). `.github/workflows/release.yml` tests, builds the four binaries, writes `checksums.txt`, and publishes the release that `install.sh` downloads.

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
