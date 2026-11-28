# pause-safely

Stop launching work. Close completed agents and interrupt active sessions using the active harness controls, then confirm writer processes have stopped. Record session IDs, worktrees, revisions, dirty files, last checks, blockers and next action in a short local handoff. Preserve worktrees and uncommitted files.

After cancellation or failure, preserve diagnostics and recovery inputs even if the work cannot continue. Remove only independently verified disposable scratch after owned processes have stopped. If shutdown cannot be confirmed, retain the affected assets and record their paths and process or session IDs for recovery.
