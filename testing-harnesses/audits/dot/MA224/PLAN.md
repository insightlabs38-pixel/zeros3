# MA224 active: carry selected MA221 onto explicitly closed DF46

DF46 closed as PARTIAL at 1c8e7a66fac81a253369c3d376e054fe6765d228.
Compose it locally against the DF45 ancestor and selected MA221 overlay.
Do not modify development branches. diff3 produced seven actual conflict
blocks. Preserve both mechanisms wherever they touch:

- Reuse audit's bounded dictionary-candidate constructor and retain
  DF46's credited old-dictionary candidate.
- Preserve ordinary/handle-aware staged reads and compact staged payload
  ownership. Copy the DF46 carry pointer into pooled workers and clear it
  on release; transport if eligible before ordinary read in both worker
  arms. Preserve the LZRC verification fallback and reverify on publish.
- Keep the audit's stable cold data/manifest split and DF46's cold
  family/lead machinery; do not change selection/placement rules.
- Resolve DF46 lead-based rebalance action order with the audit's
  opened-and-validated one-directory classification/sampling. Source
  reclassification on apply remains independent.

Normal exact DF45 producer identity plus all eight stock DF46 tests
passed, without producer table regeneration. Native P4/race, isolation
and exact build/vet pending. Do not promote this base until qualified.
