# nstack

[日本語](README.ja.md)

**Go deep. Build less. Verify more.**

nstack is a Go-based engineering toolkit for agent-assisted development, built on Lauren Tan (Poteto)’s pstack. Its shared library contains 14 workflow skills, 12 engineering principles, and seven playbooks. **Codebase First:** read the code and verify the brief against existing behavior before making the smallest useful change.

Since v0.4.1, nstack's build, tests, CI, installer and automation use the Go implementation and shared assets. Python and PyYAML are no longer required. Published tags retain the old implementation.

| Harness | Workflow Support | Native Automation |
|---|---|---|
| [Codex](docs/codex.md) | Skills, roles and manual workflow | Go `nstack review` and `check-role` using the Codex adapter |
| [OpenCode v2](docs/opencode.md) | Skills and an operator-led workflow | Unavailable ([#12](https://github.com/natori-hrj/nstack/issues/12)) |
| Claude Code | Unavailable | [Deferred (#13)](https://github.com/natori-hrj/nstack/issues/13) |
| Grok Build | Unavailable | [Deferred (#14)](https://github.com/natori-hrj/nstack/issues/14) |

**Workflow Support** installs the shared instructions and documents how to apply them in a host. **Native Automation** means nstack can enforce the review and delivery contract through an adapter. OpenCode review is a separate, operator-led read-only handoff; nstack does not certify its verdict schema, parallel writer isolation, or delivery. If a mandatory automation capability is missing, stop that run.

## Use nstack from Git

```sh
mkdir -p "$HOME/repos"
git clone https://github.com/natori-hrj/nstack.git "$HOME/repos/nstack"
```

Register the checkout's `skills/` directory once: [OpenCode](docs/opencode.md#use-skills-from-a-checkout) or [Codex](docs/codex.md#use-skills-from-a-checkout). If switching from a managed snapshot, follow the host guide to keep only one active nstack source. Skills need no nstack binary or Go toolchain.

Update with `git -C "$HOME/repos/nstack" pull --ff-only`. The host reads the same directory after the pull; use a fresh session if one already loaded older instructions.

If you need the optional Go CLI, run it from the checkout with Go 1.25 or later:

```sh
cd "$HOME/repos/nstack"
go run -mod=vendor ./cmd/nstack-codex --version
```

Use the same command prefix for `check-role` or `review`. For a review of another repository, pass its absolute path to `--repo` and use absolute paths for the brief and evidence directory.

## Install from the single binary

Use this route if you want a pinned release or a CLI without installing Go.

Use the appropriate [release asset](https://github.com/natori-hrj/nstack/releases) as `nstack` and verify its SHA-256 before running it. Linux amd64 is execution-tested; Linux arm64 is cross-built only. Other OSes are unsupported. `nstack --version` prints the version and canonical embedded asset digest.

For Codex:

Set `NSTACK_INSTALL_EXAMPLE_ROLES=1` in the shell before running this block if you also want the three example roles. The optional copy runs only after activation succeeds and skips existing role files and symlinks.

```sh
(
  set -e
  config_dir="${CODEX_HOME:-$HOME/.codex}"
  snapshot="$(nstack --version)"
  snapshot="${snapshot##*sha256:}"
  nstack install --home "$config_dir" stage "$snapshot"
  nstack install --home "$config_dir" activate "$snapshot"
  if [ "${NSTACK_INSTALL_EXAMPLE_ROLES:-0}" = 1 ]; then
    mkdir -p "$config_dir/agents"
    for agent in "$config_dir/nstack/snapshots/$snapshot"/examples/agents/*.toml; do
      dest="$config_dir/agents/${agent##*/}"
      if [ ! -e "$dest" ] && [ ! -L "$dest" ]; then
        (set -C; cat "$agent" > "$dest")
      fi
    done
  fi
)
```

For a first task, run `$setup-nstack` in a fresh Codex session (or `@setup-nstack` after following the [OpenCode guide](docs/opencode.md)) to confirm discovery and role settings. Then invoke `$natori-mode` or `@natori-mode` with the outcome and an observable check, for example: “Fix duplicate imports on retry; importing the same file twice must leave one record.” Use the [skill guide](docs/skills.md#choose-a-skill) to pick a narrower workflow as needed. The installer does not write model, reasoning, or authentication settings.

Stage a new snapshot ID and activate it to update. Activate a previous complete ID to roll back. Both hosts can coexist at separate homes. For old direct copies, plugins, or Python-managed snapshots, see the [migration guide](docs/migration.md). Resolve duplicate skill sources before activating and verify the resolved paths in the host.

The binary needs no Python, PyYAML or Go toolchain at runtime. Workflow Support still needs the chosen harness; Codex automation needs Git, Codex CLI with approved OAuth, your quality-gate commands, and `gh` for PR delivery. The installer needs Linux procfs, flock, atomic rename and user extended attributes, and managed directories owned by the current user and writable only by that user. Staging is outside discovery; an interruption may leave private scratch. Atomic activation is not a guarantee of power-loss durability.

## Standalone Go binary

Use Go 1.25 or later (verification pins Go 1.27.4). Build from the exact approved source:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
  go build -mod=vendor -trimpath -buildvcs=false -o nstack-linux-amd64 ./cmd/nstack-codex
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 GOARM64=v8.0 \
  go build -mod=vendor -trimpath -buildvcs=false -o nstack-linux-arm64 ./cmd/nstack-codex
sha256sum nstack-linux-amd64 nstack-linux-arm64 > SHA256SUMS
sha256sum -c SHA256SUMS
```

## Develop and verify

Maintainers can push small, verified changes directly to `main`. Open a PR when discussion or review is useful. Tag and publish a release when there is a binary worth distributing; Git users do not need a release to pick up changes.

On Linux, use Git and Go with the vendored modules. A C compiler is needed for the race detector:

```sh
go vet -mod=vendor ./...
go test -mod=vendor ./...
CGO_ENABLED=1 go test -mod=vendor -race ./...
```

CI verifies the exact PR head or main push SHA. `common` runs the Go tests, race tests and reproducible distribution checks; `validate` adds [native offline Codex verification](docs/codex.md#verification). The tests use disposable Git repositories and protocol doubles. Authenticated model tests are separate.

Before approving a release candidate, set `planned_version` to the planned version (without `v`) and pass it to the distribution metadata test. Check that the rebuilt binary's `--version` reports the same version.

```sh
NSTACK_RELEASE_VERSION="$planned_version" go test -mod=vendor -run '^TestCodexDistributionMetadata$' .
```

See the [v1.1.0 release notes](docs/releases/v1.1.0.md) for the latest changes, and the [adapter contract](docs/adapters.md) for the support scope and delivery boundaries.

[Skills](docs/skills.md) · [Upstream provenance](docs/upstream.md) · [MIT](LICENSE) · [Upstream MIT](LICENSE-upstream) · [v0.3.0 reference](docs/v0.3.0.md)
