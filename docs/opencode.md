# OpenCode v2 Workflow Support

[日本語](opencode.ja.md) · [Support matrix](../README.md)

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

Wait for discovery and check that all 26 nstack skills resolve to the checkout. If paths are stale, see the [refresh note](#refresh-a-loaded-project) below.

## Install a pinned snapshot instead

Remove any checkout entry or other active nstack source before activating:

```sh
(
  set -e
  config_dir="${XDG_CONFIG_HOME:-$HOME/.config}/opencode"
  snapshot="$(nstack --version)"
  snapshot="${snapshot##*sha256:}"
  nstack install --harness opencode --home "$config_dir" stage "$snapshot"
  nstack install --harness opencode --home "$config_dir" activate "$snapshot"
)
```

OpenCode discovers `skills/nstack-managed`; the link selects a complete snapshot under `nstack/snapshots`. Activate a new ID to upgrade or the previous complete ID to roll back. The installer rejects same-ID conflicts in the selected directory, including root Markdown files. It leaves other search roots and configuration untouched. Avoid registering the library twice, including via explicit `skills` sources or at both project and user scope.

## Refresh a loaded project

Verify in a fresh location. To refresh an already loaded project on OpenCode 2.4.2, first confirm its server's `/openapi.json` lists the location-scoped `debug.location.evict` operation. When that project is idle, run the following from its root using `location` from the lookup above. `/reload` and `POST /api/location/reload` refresh **all** loaded locations in 2.4.2; adding a location query does not scope them.

```sh
opencode api delete "/api/debug/location?location%5Bdirectory%5D=$location"
```

Repeat the skill lookup. Wait for discovery and confirm each of the 26 IDs resolves to its file in the checkout or active snapshot you selected.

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

Replace `ABSOLUTE_CHECKOUT_SKILLS` with the absolute path to the checkout's `skills/` directory. For a managed snapshot, run this lookup after activation and replace the checkout rule with one rule for each of its two paths. OpenCode can reference a supporting file through the managed link or its resolved path. Keep the reviewer’s write tools denied and recheck the paths after activating a different snapshot. The `skill` permission alone does not grant reads of supporting files.

```sh
(
  set -eu
  config_dir="${XDG_CONFIG_HOME:-$HOME/.config}/opencode"
  managed_link="$config_dir/skills/nstack-managed"
  if [ ! -L "$managed_link" ] || ! active_skills="$(readlink -e -- "$managed_link")" || [ ! -d "$active_skills" ]; then
    printf 'No active OpenCode skill snapshot at %s\n' "$managed_link" >&2
    exit 1
  fi
  printf 'ABSOLUTE_MANAGED_LINK=%s\n' "$managed_link"
  printf 'ABSOLUTE_ACTIVE_SNAPSHOT=%s\n' "${active_skills%/*}"
)
```

3. State the expected result and check it through the normal entry point. Keep one writer. Give a fresh independent read-only session the revision or diff, acceptance criteria and minimal context. Verify effective tools and enforce read-only access separately if required; role configuration alone does not prove filesystem confinement. Stop if required permissions cannot be established.
4. Check fixes against the original acceptance criteria. After two failed fixes on the same premise, apply `principle-attack-the-premise` before trying again. Run the required gates on the final change and report remaining limitations briefly. Commits, push and PRs follow repository authorization; merges, release publication and destructive actions need explicit authorization. Verify the exact delivered SHA before declaring delivery.

This is an operator-led workflow. OpenCode 2.4.2 did not enforce the requested arbitrary verdict schema in the tested session path, and parallel writer confinement is unproved. A manual review or local JSON check does not meet the Native Automation contract. `nstack review` uses Codex; no OpenCode adapter or automatic fallback exists.

Keep writes serial on the shared OpenCode service. Git worktrees and per-session edit permissions aid ownership, but the G5 evaluation ([#12](https://github.com/natori-hrj/nstack/issues/12)) found they did not prove filesystem confinement or process-tree teardown. They are not a parallel-write preflight. The [Codex route](codex.md#parallel-independent-tasks) is a separate, opt-in workflow.

[OpenCode skills](https://opencode.ai/docs/skills) · [Agents](https://opencode.ai/docs/agents) · [Models](https://opencode.ai/docs/models)
