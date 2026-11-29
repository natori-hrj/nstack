# OpenCode

[日本語](opencode.ja.md) · [Quick start](../README.md)

## Use skills from a checkout

After [cloning nstack](../README.md#use-nstack-from-git), add the checkout to `skills` in `~/.config/opencode/opencode.json(c)` (or under `$XDG_CONFIG_HOME`). Keep any unrelated entries.

```json
{
  "skills": ["~/repos/nstack/skills"]
}
```

If you used the snapshot installer, move the old `skills/nstack-managed` symlink from the OpenCode config directory outside discovery and keep its target for rollback. Use only one nstack source per host; check global and project `.opencode`, `.claude`, `.agents` and explicit `skills` entries for older copies. Update the checkout with `git pull --ff-only`.

## Verify discovery

From the project where you use OpenCode, look up the effective paths:

```sh
location="$(jq -nr --arg directory "$PWD" '$directory|@uri')"
opencode api get "/api/skill?location%5Bdirectory%5D=$location" | jq -r '.data[] | [.id,.path] | @tsv'
```

Wait for discovery and check that all 26 nstack skills resolve to the checkout. Start a fresh session if the current one has already loaded older instructions.

## Select roles and run serially

1. Start a session in the target project. Use `@setup-nstack` to inventory the active paths, identity, model and access. Use `@natori-mode` with an observable acceptance check. The skill links to local playbooks and calls the shared skills; use OpenCode's `@skill-id` or `skill` tool when following a shared skill reference.
2. Choose your implementation model and reasoning variant in your client. For persistent roles, add the following **example** entries to your own `opencode.json(c)` with actual provider/model IDs and variants available to your account. Keep unrelated settings; verify the session's effective selection. A standalone review session must explicitly select the review model and variant; changing its agent alone may keep the previous model.

```json
{
  "agents": {
    "nstack-implement": {
      "description": "Serial implementation against an observable acceptance check",
      "mode": "primary",
      "model": "provider/implementation-model#variant"
    },
    "nstack-review": {
      "description": "Independent review of an exact candidate",
      "mode": "all",
      "model": "provider/review-model#variant",
      "permissions": [
        {"action":"*","resource":"*","effect":"deny"},
        {"action":"read","resource":"*","effect":"allow"},
        {"action":"glob","resource":"*","effect":"allow"},
        {"action":"grep","resource":"*","effect":"allow"},
        {"action":"skill","resource":"*","effect":"allow"},
        {"action":"external_directory","resource":"ABSOLUTE_CHECKOUT_SKILLS/*","effect":"allow"}
      ]
    }
  }
}
```

Replace `ABSOLUTE_CHECKOUT_SKILLS` with the absolute path to the checkout's `skills/` directory so the reviewer can read playbooks and other supporting files.

For independent review, give a fresh read-only session the revision or diff and expected behavior. Check its actual tool permissions; the example is not filesystem confinement. Keep writers serial when you cannot verify separate writable scopes.

[OpenCode skills](https://opencode.ai/docs/skills) · [Agents](https://opencode.ai/docs/agents) · [Models](https://opencode.ai/docs/models)
