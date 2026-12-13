# MA2851: keep prototype signature columns immutable across retire forks

A retirement-only successor gets a separate append claim. Clip the
inherited signature column's spare capacity when it takes the old
records, just like the descriptor slice in the retire-only path.
An append on one branch can no longer overwrite a sibling
publication's future signature slot. The prefilter still confirms
the complete stored pack ID, tier and physical live bit.

The dense sibling and replacement tests passed with the corrected
column. Both native focused and race runs passed five groups,
including reader survival, republishing, and active-segment seal
controls. This fixes a lifetime hazard in the **audit prototype**,
not an existing production defect and not an adoption decision.
The remaining question is actual amortization across segment churn
([MA2852](../ma2852/PLAN.md)). [Race evidence](raw/race.log.gz).
