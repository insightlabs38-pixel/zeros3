# LR320: simple quarter-span policy fails the frozen gate

**NEGATIVE_WITH_EVIDENCE for the automatic rule.** Actual candidate passes a per-Verify disk eligibility floor through the scan context, not a global bypass toggle. 96 clean native Verify runs and 864 exact post-proof 4 KiB receipts on disjoint older archive releases and a separate mixed-size layout. Absolute cache budgets 1, 2, 4 and 64 MiB, same-code A/A and opposite affinity order. No defaults changed.

- Mixed workload (30.18 MB native remote extents): active at 1, 2 and 4 MiB, cache page writes 30–50% lower, total proof and hot-demand bytes within A/A plus 2% in every active cell.
- Archive workload (6.80 MB remote extents): active at 1 MiB, cache page writes 42–51% lower, but pin 0 required 13.70 MB vs exact 12.73 MB in both baseline arms, **+7.6%**. Pin 8's active result stayed within A/A. This violates the frozen remote-byte gate, even though the original LR319 demonstrated a two-family very-small-cache opportunity.
- Both normal 64 MiB lanes matched traffic and writes exactly. Inactive 2 MiB archives pin 8 landed 8.1% outside the two local A/A values; this is evidence of ordering/eviction variance on a path where the policy did not trigger, not a benefit or a reason to waive the active failing lane. No WAN or device-write claim.

Do not change the default or tune the threshold to this holdout. Keep exact runnable candidate, compare logs, and investigate an explicit observed reuse-distance signal before revisiting. Offload cohort order and read dependencies, not total pack bytes alone, are likely relevant; that is a hypothesis, not a proven explanation.
