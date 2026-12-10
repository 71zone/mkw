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

## Agent skill

The binary embeds a skill that teaches coding agents when and how to use `mkw`.

```sh
mkw skill install                 # to ~/.omp/agent/skills/mkw/SKILL.md
mkw skill install --to claude     # to ~/.claude/skills/mkw/SKILL.md
mkw skill install --to ./skills   # to any skills directory
mkw skill print                   # write SKILL.md to stdout
```

Install is idempotent: it overwrites the file with the version embedded in your binary. Run it again after `mkw update`.

## Update and version

```sh
mkw version         # print the version ("dev" for a source build)
mkw update --check  # report whether a newer release exists
mkw update          # replace this binary with the latest release
```

`mkw update` downloads `mkw_<os>_<arch>.tar.gz` from the latest [71zone/mkw](https://github.com/71zone/mkw/releases) release, checks its SHA-256 against `checksums.txt`, and replaces the running binary atomically. A source build refuses unless you pass `--force`.

Interactive runs print a one-line hint on stderr when a newer release exists. It checks at most once a day (1 s timeout, cached in `~/.local/state/mkw`) and never prints with `--yes` or when output is piped. Set `MKW_NO_UPDATE_CHECK=1` to turn it off.

| Variable | Meaning |
| :--- | :--- |
| `MKW_NO_UPDATE_CHECK` | disable the daily hint |
| `MKW_STATE_DIR` | cache directory (else `$XDG_STATE_HOME/mkw`, else `~/.local/state/mkw`) |
| `MKW_UPDATE_API` | GitHub API root (mirror, testing) |
| `GITHUB_TOKEN`, `GH_TOKEN` | optional; lifts the anonymous API rate limit (else `gh auth token`) |

## Release

Commit with [Conventional Commits](https://www.conventionalcommits.org) (`feat:`, `fix:`, ...) on `main`. [release-please](https://github.com/googleapis/release-please) keeps one release PR open with the next version and `CHANGELOG.md`. Merging it tags the release; `.github/workflows/release.yml` then tests, runs `scripts/dist.sh` (four binaries with `-X main.version`, plus `checksums.txt`), and attaches them to the release that `install.sh` and `mkw update` download. Pushing a `v*` tag by hand builds and attaches the same assets.

The repo setting "Allow GitHub Actions to create and approve pull requests" must be on.

## Layout

```text
cmd/mkw/              flags, wiring, skill install, self-update
skills/               embedded agent skill (SKILL.md)
scripts/dist.sh       release asset build
internal/scaffold/    Spec, templates (embedded), Render, Create
internal/vault/       Obsidian vault discovery
internal/wizard/      interactive prompts
```

Run `make test` for vet and tests. Needs `git`; `mani` only for the optional sync prompt.
