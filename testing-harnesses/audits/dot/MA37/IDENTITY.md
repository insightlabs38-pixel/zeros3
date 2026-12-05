# Preserve the real copy contract, and report ties

The first diagnostic asserted that a persisted locator's exact *same-tier* physical choice always matched a newly built resident index, even after reopen. The untouched stock build disproved it on the gate-off 8,192-primary fixture at record 1189. The adaptive build (which is inactive on that fixture) hit the identical witness. Both copy lists were byte-identical, and both locations were hot. Nothing about the candidate introduced this case.

The final differential test therefore retains the stronger measurable facts: complete normalized physical copy sets; exact selected tier; exact digest and a real member of that set. It separately counts different same-tier choices rather than silently dropping the observation. Signed whole/range reads and deep verify check actual byte semantics. Physical copy tie stability across shape changes is a follow-up for read-predictability work, not data loss or a reason to weaken verification.

The existing-sidecar negative control covers the other critical boundary: build a genuine prior run, append 32 ordinary healthy uncovered pack files to the disposable inventory, and reopen. The candidate still births exactly 32 runs for those uncovered packs before normal merges, with both old and new copies discoverable. The cold-bootstrap gate must not be used merely because *some* packs are uncovered.
