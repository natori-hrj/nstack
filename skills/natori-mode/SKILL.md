---
name: natori-mode
description: Route a rigorous engineering task to one nstack workflow.
---

**Codebase First.** Read the relevant code, callers, repository instructions and checks. Compare the brief with what the code does. Pin a baseline and an executable acceptance check before editing.

Read only the applicable playbook: [bug fix](./playbooks/bug-fix.md), [feature](./playbooks/feature.md), or [refactoring](./playbooks/refactoring.md) for a new task; [session pickup](./playbooks/session-pickup.md) when resuming or extending unfinished work. Investigate read-only; use `blast-radius` before broad changes, `architect` for a consequential design choice, and `interrogate` for required or consequential independent review.

Use native harness controls first. Proceed with authorized, reversible work; test a premise you can settle locally instead of asking. Stop affected work if a required capability, approval, or playbook is missing. Use `setup-nstack` when a role or access route needs verification.

Record the base, exact candidate (diff and untracked inputs or revision), checks, reviewer and gaps. Repeat affected checks and review after changes; run required gates on the final candidate. Distinguish local, CI and provider evidence. Follow project delivery authorization and [workspace cleanup](./playbooks/refactoring.md#workspace-cleanup).
