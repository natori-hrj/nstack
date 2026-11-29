---
name: swarm
description: Run independent tasks in parallel with explicit ownership and isolation.
---

Record dependencies, exact write ownership, a common base for independent tasks, and a check for each result. Serialize overlapping scopes; start dependent tasks from the verified revision they need.

Before enabling concurrent writes, verify the host's filesystem and process boundaries. Use a separate session, branch and writable checkout per owner. A Git worktree and a tool allowlist alone are not proof of confinement. See the [host routes](../../docs/adapters.md). If parallelism is optional and the serial route meets every mandatory capability, run serially. Otherwise stop affected work and report the blocker.

On cancellation, stop owned sessions and confirm teardown before integrating or cleaning up. Collect exact bases, candidate revisions, checks and blockers. One coordinator integrates verified results in dependency order, reruns affected checks on the combined candidate, and uses `interrogate` for independent review. Follow repository delivery authorization.
