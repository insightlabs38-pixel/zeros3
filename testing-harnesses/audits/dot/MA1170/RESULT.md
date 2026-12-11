# MA1170: release archive and actual parallel attribution

**Decision: hold parallel/default promotion; follow the small serial case.**
Same native DF69/70 pinned source and standard verified staging. Clones of
the same store produced identical pack IDs, source probe counters, and
pack writes across 48 arms; 96 signed replays and all deep checks passed.
Real inputs are unmodified decompressed release tar streams plus one labeled
mixed stream with nginx gzip appended to the curl tar.

| Fixture | Workers requested | Paired CPU median | Actual parallel writer |
|---|---:|---:|---|
| curl 25.0 MB | 1 | 0.979× | no |
| curl 25.0 MB | 4 | 0.972× | yes, 12 memo hits |
| nginx 7.94 MB | 1 | 0.919× | no |
| nginx 7.94 MB | 4 | 0.865× | no, smaller than batch threshold |
| curl + nginx gzip | 1 | 0.960× | no |
| curl + nginx gzip | 4 | 1.201× | yes, 12 memo hits |

All four nginx serial pairs improved (0.895–0.955×); allocated bytes
increased 1.4% median, with about 330 KB charged. The curl and mixed timing
ranges crossed parity. The four-worker mixed median did not qualify; one
four-worker curl arm was 2.34× even though the three others were faster.
Do not report a parallel nginx improvement because that writer remained
serial. MA1171 checks size/budget against independent release artifacts.
