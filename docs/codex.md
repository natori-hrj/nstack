# Codex

[日本語](codex.ja.md) · [Quick start](../README.md)

## Use skills from a checkout

After [cloning nstack](../README.md#use-nstack-from-git), link its skills into Codex's user skill directory:

```sh
codex_home="${CODEX_HOME:-$HOME/.codex}"
mkdir -p "$codex_home/skills"
ln -sT -- "$HOME/repos/nstack/skills" "$codex_home/skills/nstack"
```

If migrating from an older installation, move the old `"$codex_home/skills/nstack-managed"` link outside discovery and disable any duplicate nstack plugin. In a fresh session, confirm that `$nstack:setup-nstack` and `$nstack:natori-mode` point to the checkout.

## Optional roles and review

Copy the [example agent TOMLs](../examples/agents/) you want to `"$codex_home/agents/"` without overwriting existing files. Choose the model and reasoning effort in Codex.

For independent review, give a fresh read-only session the candidate and expected behavior. A custom review agent inherits the parent's sandbox; from a writable session, start a separate `codex exec -C <worktree> --sandbox read-only -m <model>` session. For simultaneous writers, give each one a separate worktree and verify its actual writable paths.

[Codex skills](https://developers.openai.com/codex/build-skills) · [Codex subagents](https://developers.openai.com/codex/subagents)
