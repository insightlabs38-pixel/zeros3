# LR223: the production planner can find the tested relative translation

Load the same verified original Lua and nginx release pairs into disposable stores, then run the native optimizer and archive finalizer. Toggle only the existing compiled-transform option inside each matched policy. The archive uses its default read weights; the read-weighted lane uses explicit weights 2 and 3. After storing the chosen result, reopen, compare both visible release bodies and ranges, and deep verify the store. The engine's CLI default leaves compiled transforms off.

With the existing option enabled, relative translation was selected for the newer release in every cell. Without it, archive selected canonical-codec representation and the read-weighted lane retained ordinary CDC. Native totals include non-pack files.

| Cohort and policy | Total allocated, flag off → on | Pack-only allocated, off → on |
|---|---:|---:|
| Lua archive | 573,440 → 606,208 B | 450,560 → 376,832 B |
| Lua read-weighted | 872,448 → 606,208 B | 753,664 → 376,832 B |
| nginx archive | 1,871,872 → 1,859,584 B | 1,536,000 → 1,290,240 B |
| nginx read-weighted | 2,912,256 → 1,859,584 B | 2,580,480 → 1,290,240 B |

The native option avoids much of the modeled archive replay cost, but compared with untransformed CDC the model still predicts roughly 3× higher cold 4 KiB work. These model figures are not measured p95. on/off planner tries rose 3 → 6 with candidate phase roughly 1–5 s on these two pairs. The gap between pack and complete physical savings matters; do not make the option a default based on pack bytes. Next price the survivor after the basis is pruned and isolate layout choices that can explain the gap.

Reproduce at selected MA443 with LR222's pinned archive inputs and helper, the tracked native test helpers, and this test, using go test -run '^TestLR223NaturalReleaseOptimizer$' -v.
