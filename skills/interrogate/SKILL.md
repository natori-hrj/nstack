---
name: interrogate
description: Independently verify consequential changes and close findings with evidence.
---

Use the active adapter to launch the configured independent reviewer in an enforced read-only session. Give the reviewer the exact candidate revision or diff, behavioral contract and minimal context. If independent review is required and the route is unavailable, report the blocker.

Record location, evidence, actual and expected behavior, impact and suspected root cause. Reproduce defects before remediation where feasible. Explain when static evidence is sufficient. Distinguish acceptance violations from optional improvements and scope changes. Group findings by root cause and rerun affected checks on the revised candidate.

Follow the project review budget, defaulting to at most two fix-and-recheck rounds after initial review. After two failures at the same gate on the same premise, stop patching, test the premise directly and use `architect`. Escalate scope or contract changes, and hand off unresolved findings with exact revision and evidence.

If the budget ends on `CHANGES_REQUIRED`, keep that verdict attached to the reviewed revision. If a final remediation exists, freeze its exact tree (including new files) and mark it `UNREVIEWED_FINAL_DIFF`. Retain the comparison base, prior candidates and verdicts, finding IDs, remediation diff, and gate commands and results. Delivery stays blocked. Record the operator's decision to leave it blocked or authorize a separate budget of one fresh independent review of the frozen final remediation. Record the original budget and its use, the new budget, both candidate identities, and the operator's authorization before dispatch. Do not restart the standard loop.

Use the established reviewer model and effective read-only permissions in a fresh context. Rerun the required gates on the exact final candidate. Give the reviewer the previous verdict and findings, the final remediation diff, and the original acceptance. Ask for a verdict on the exact final candidate covering the remediation, all tracked findings and regressions in affected behavior. Append the new verdict and reviewer evidence; keep all previous records. Only an independent `PASS` for that exact candidate can proceed through the usual authorized delivery gates. A failed, unavailable or inconclusive attempt keeps delivery blocked; no retry, model fallback, or approval by the operator in place of review.

For an operator-authorized one-invocation workflow, use the active adapter's documented host entrypoint when native delegation cannot enforce the review permissions. Treat authentication, sandbox, and model verification failures as delivery blockers.
