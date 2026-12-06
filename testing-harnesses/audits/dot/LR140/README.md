# LR140: Real folded LIST workloads bound cheap seeks differently

**PROMISING only for MA10 scratch reuse.** No fixed delimiter jump
threshold won across shapes. Retain the existing threshold and test a
geometry-aware switch separately. The MA10 original re-applies verbatim
at the current baseline (zero fuzz, ordinary line relocation).

| Folded 32-results example | Threshold 8 | Alternative | Scratch bytes/page |
|---|---:|---:|---:|
| 128 keys/group, checkpoint | 42.38 µs | 30.48 µs at 1 | 6,600 either way |
| 128 keys/group, checkpoint | 42.38 µs | 40.40 µs with iterator reuse | 6,600 → 3,016 |
| 3 keys/group, checkpoint | 7.26 µs | 17.65 µs at 1 | 2,168 → 6,637 |
| 16 keys/group, edited overlay | 53.94 µs | 49.99 µs without seek | 6,597 → 2,160 |
| Mixed widths, checkpoint | 15.48 µs | 19.19 µs at 1 | 4,219 → 5,685 |

40 actual checkpoint and overlay cells, including plain scans; 2,160 timed
panels and 14,580 exact page receipts. Independent lexical full listing
model confirmed ordered results, markers and deletion handling. Probe
hashing was outside selected timing and allocation measures. Short
microsecond times are noisy; deterministic heap improvements are stronger
than a general speed claim. Exact preview SHA-256:
2736def76229004ec582466bab55b4692d1bcfc82ec14ba0e8411dec83f68de2.

No signing, manifest materialization, network or new persistent index
in this unit. For a successor, consider using the V4 page directory
only to estimate whether the group spans the next physical page; retain
the same logical page skip/end and compare edited overlays separately.

The iterator-only preview also passed the pinned list XML, delimiter,
Unicode and cursor cases, native namespace model and concurrent
consolidation, and the official DF45 guard under race (27.423 s).
Standalone build, vet and zero-fuzz reconstruction passed.
