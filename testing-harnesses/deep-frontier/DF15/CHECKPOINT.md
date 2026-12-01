# DF15 checkpoint

Status: CLOSED · negative for native storage adoption, with a bounded
exact oracle and a quantified DF16 handoff.

- Preregistration, decomposition, oracle and first native receipts are at
  `ce369d5`; the frozen confirmation protocol is at `55c6c4d`.
- Window loss dominates the fine-grained penalty: 1 KiB MDN fragments
  cost +27% with their history and +664% as independent records.
- Exact boundary snapping recovered at most 1.35%; the crossing-match
  model reached 52–88% of that with no compression calls.
- The exact joint MILP beat CDC by 9–49% on M4 member histories but
  stayed 19–87% above native delta on every authentic instance.
- Program-budget delta frames gained 4.3% (MDN) and 1.8% (M4 tar) in
  development. On seven held-out families they saved 1.5% once, lost
  1.4% once and slowed small-object reads 4×. The frozen rule rejected
  them; the engine is unchanged and the rule is kept as `framing.patch`.
- Two acquisitions agreed on 143 of 147 allocation states.
- Race, fuzz, corruption and affected-suite runs passed with the patch;
  the default build matches DF14's engine.
- DF15 ends the authorized scope. DF16 implications are in the report.

[Report](README.md) · [Method](METHOD.md) · [Reproduction](REPRODUCE.md) · [Evidence](raw/)
