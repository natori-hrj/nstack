# refactoring

Use existing behavioral checks or pin missing coverage before moving code. Find a layer, branch or duplicated decision you can remove. Migrate its callers in small steps and recheck the same behavior through the normal entry point.

## Workspace cleanup

On completion, preserve the candidate and verification evidence, then use native harness and Git controls to close owned sessions and remove disposable worktrees, clones, caches and build outputs. Before removal, verify ownership, Git state and reachability, references, and that no work or process still uses the asset. Preserve uncommitted work, user files, active snapshots and rollback assets. Follow project authorization; leave uncertain assets in place and report them. For cancellation or failure, follow [pause safely](pause-safely.md).
