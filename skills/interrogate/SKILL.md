---
name: interrogate
description: Independently verify consequential changes and close findings with evidence.
---

Use a fresh independent reviewer with effective read-only access. In OpenCode, use the configured read-only reviewer or hand off to a separate read-only session. In Codex, use `nstack_review` from a read-only parent or start a separate session with `--sandbox read-only` and the selected review model.

Give the reviewer the exact revision or diff, contract and minimal context. For each finding report location and evidence, affected contract, reproduction or test, actual and expected behavior, impact and root cause. Independently reproduce before remediation where feasible. Accept rigorous static security or architecture evidence with the reason execution is impractical. Group common root causes and distinguish defects from optional improvements and new requirements. Verify fixes against the original contract. After two failed fixes on the same premise, apply `principle-attack-the-premise` before another attempt. Escalate unresolved architecture disagreements and stop when findings are resolved or explicitly handed off.
