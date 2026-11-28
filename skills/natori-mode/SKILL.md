---
name: natori-mode
description: Route a rigorous engineering task to one nstack workflow.
---

Inspect the request, repository instructions, worktree state and existing verification commands. Define observable behavior and an executable acceptance check.
Read the applicable playbook in this directory. If a required playbook is inaccessible, report the blocker before acting. For investigation, stay read-only and trace the contract. For design uncertainty use the `architect` skill.
When delegation is useful and authorized, use the configured implementation, defensive security or independent review role. For model and access selection, follow the `setup-nstack` skill. If a required route is unavailable, report the blocker.

Use `blast-radius` before broad changes, `tdd` when a failing check clarifies the contract, and `interrogate` when independent review materially changes confidence.

Before delivery record the base, exact candidate (full diff and untracked inputs if uncommitted), checks and results, reviewer and reviewed candidate, and gaps. Rerun affected checks and review after changes; run required gates on the final candidate. Distinguish local, CI and provider evidence. Follow [workspace cleanup](playbooks/refactoring.md#workspace-cleanup) and project delivery authorization.
