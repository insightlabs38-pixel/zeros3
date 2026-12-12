# MA1834: Pre-size each raw window slot to its own largest window

DF79 native prototype, same three record layouts as LR605. Two rotated
fresh-process trials per arm; every arm uses the 1 MiB borrowing gate.
Compare exact growth (incumbent staging prototype), rounding to 256 KiB,
and a metadata-only pass over existing window boundaries to find each
slot's maximum. The pre-pass neither reads pack bytes nor skips verification.

| Mixed-size lane | Total allocated | Cumulative slot capacity allocated | Max current owned capacity |
|---|---:|---:|---:|
| Exact growth | 36.88 MB | 32.00 MB | 12.96 MB |
| Round | 24.38 MB | 19.40 MB | 13.11 MB |
| Pre-size from actual windows | 17.69 MB | 12.96 MB | 12.96 MB |

The 8 KiB control never allocated a slot. At 256 KiB, pre-size left
the 16.78 MB slot capacity and 21.1 MB total allocations effectively
unchanged. Across 18 runs, 576 records were copied per run with identical
output-byte counts within each lane; all 54 reopened signed ranges matched.
The owned-capacity maximum is not process RSS. This is not a time claim;
some elapsed runs had large outliers. Startup prescan and use across
multiple output packs need separate qualification.

Reproduce with the adjacent launcher, generator and Go test using
MA1828-generated engine, LR596 corpus and the signed fixture helper.
