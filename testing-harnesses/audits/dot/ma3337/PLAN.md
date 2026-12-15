# MA3337: Qualify the loose-prefix deadline on DF103

Retain the earliest unpaid prefix rather than replacing it
with the last prefix, and merge that deadline with the existing
temporary-file deadline on the current idle snapshot. Preserve
packing eligibility, the incumbent durability/drain conditions,
the 24-hour periodic safety recheck, and existing temporary and
segment wake behavior. Do not change the pack format or policy.

Prove actual quiet-gate behavior and eight paid files, ordinary
and race, then qualify exact reversible source and Linux builds.
No older producer stamp is reused.
