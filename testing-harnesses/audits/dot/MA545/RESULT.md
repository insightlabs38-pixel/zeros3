# MA545: field-only reader preserves compact layout gains and shrinks the common frame

Exact candidate 64278ada723373f7da983bfb35dfd18ec9edfe374068f28ec778948451a2106f above held MA540. Native page preparation stack reservation: **768 B selected MA524, 928 B compact MA540, 608 B compact+fields MA545**. Removing a by-value expansion explains the machine-code frame change; these measurements alone do not establish causation of timing differences.

**34,560 exact ranges** across five real profiles, three sizes, eight runs (stock, stock alias, compact, field-view). Native producer witness, parsed layout, Zstd multiblock and parallel exact tests passed. 4 KiB retains almost all of MA540's heap reductions in wide HAR561 (~20%) and independent Gisette dictionary 1024 (~24%), same wire. 64 KiB dictionary 256 CPU was **0.90×/0.98× relative to stock aliases** and **0.956×/0.985× relative to compact** in the new pairs. This aligns with the hypothesis but is not a large isolated CPU effect. HAR561 dense still had one 1.12× alias-adjusted cycle, so keep appropriate controls rather than generalizing.

Next [MA546](../MA546/PLAN.md) applies the validated per-process pin sensitivity to the contentious dense dictionary lane. Candidate remains outside the selected chain while pinned repetitions, any final forwarding, actual producer CPU controls and race remain pending.
