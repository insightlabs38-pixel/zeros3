# MA3371: integrate the exact point shortcut without stacking stamps

Use pristine DF103, the tested MA3358 writer, and the MA3368
planner that already includes the current ordered broad walk.
Do not apply it on top of MA3366, which already includes a
different standalone planner stamp. Do not include age-only
experiments. Require the point and prefix protected paths to
write zero frames on a genuine checkpoint, then eight sparse
frames and identical retained history after reopen.

Start only once MA3368 and MA3366 are sealed. This is a
reusability/correctness gate, not another claim about total
CPU or storage beyond the separately measured components.
