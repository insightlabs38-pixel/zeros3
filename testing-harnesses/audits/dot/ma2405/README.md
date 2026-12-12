# MA2405: measure whether unused solver rollback copies matter

With local partition snapshots fixed, independently avoid allocating copies in (1) current and local modes, which never take the restore branch, and (2) group starts that find no eligible move. The second case still samples the same starting objective and takes the rollback copy before the first mutation. The oracle snapshot and all acceptance rules are unchanged. Replay two stock authority fingerprints with deep verification for each of the four combinations, and count actual snapshots and copied entries. Do not claim allocator or CPU improvements from these counters alone. Separate from MA2404; run after the exact contiguous/local base qualified.


## Result

All eight real optimizer runs retained the exact serialized authority fingerprints, readback and deep verification. At 24 histories with local snapshots already in use, skipping current/local saves alone reduced the number of copies 144→96; lazy no-op group snapshots alone also reduced it to 96; applying both yielded 48. Copied slots were 576→384→192 in the individual and combined arms respectively. The six-history fixture showed the same proportional result (36→24 or 12 copies).

This is only ~1.5 KB less selection payload on the 24-history fixture, plus fewer allocations. Keep the experiment as a reusable option; the main combined MA2409 qualification stays on the two selected patches, and this study did not measure a whole optimizer CPU or RSS difference. A larger single-partition workload is a better condition for assessing whether removing full clones is useful.
