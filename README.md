# nstack

[日本語](README.ja.md)

**Go deep. Build less. Verify more.**

nstack is a collection of skills for OpenCode and Codex, based on Lauren Tan (Poteto)’s pstack. It includes 14 workflow skills, 12 engineering principles, and seven playbooks. Start by reading the relevant code and checking the brief against existing behavior.

## Use nstack from Git

```sh
mkdir -p "$HOME/repos"
git clone https://github.com/natori-hrj/nstack.git "$HOME/repos/nstack"
```

Register the checkout's `skills/` directory once: [OpenCode](docs/opencode.md) or [Codex](docs/codex.md). To update from `main`:

```sh
git -C "$HOME/repos/nstack" pull --ff-only
```

Try `@natori-mode` in OpenCode or `$nstack:natori-mode` in Codex with an outcome and an observable check: “Fix duplicate imports on retry; importing the same file twice must leave one record.” See the [skill guide](docs/skills.md) for narrower workflows.

## Develop and verify

Read the changed skills and check their links and discovery in the affected host. When behavior changes, try the workflow through its normal entry point. Maintainers can push small, verified changes to `main`; use a PR when discussion or review is useful.

[Upstream provenance](docs/upstream.md) · [MIT](LICENSE) · [Upstream MIT](LICENSE-upstream)
