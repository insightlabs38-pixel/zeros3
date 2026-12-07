# LR154 frozen bounded-layout evaluation
Keep all LR153 histories as reference, not independent confirmation.
New native holdouts: sliding prefix cohorts, alternating reuse of
families, and narrow histories with sparse tail updates. Do not use
holdout outcomes to alter definitions in this pass. Compare global
digest at 256 KiB, cohort+walk hard splits, sharedness hard splits,
soft birth-walk (join consecutive groups), soft coordinate-walk
(scan rank globally), and one fit guard: if total minimum full slabs
would fit in eight FDs, select soft birth-walk; use hard birth-walk
otherwise. Also evaluate 64/1024 KiB as characterization, not to pick
a winning cap. Compare every retained prefix. Primary 256 KiB gate:
no >10% initial file-open increase versus global on any new fixture;
>=10% median last-root physical-model saving; no >1% initial
allocation growth. Validate independently on physical filesystem
before any default. No timing or flash inference from the replay.
