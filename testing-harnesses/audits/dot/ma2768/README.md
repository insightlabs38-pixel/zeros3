# MA2768: exact compact locator bounds in physical packs

The in-memory bounds use one base and 16 cumulative byte endpoints
after normal fingerprint-section validation. All runs fit on
the two ordinary cohorts; an overfull block retained the dense
representation in the deterministic Go control. No file change.

| Physical fixture | Persisted rows / runs | Retained run index bytes, dense → compact | Open allocation |
|---|---:|---:|---:|
| 262,144 records | 229,376 / 7 | 699,356 → 541,632 (−22.6%) | +0.6% |
| 524,288 records | 512,000 / 8 | 1,540,552 → 1,202,600 (−21.9%) | +1.2% |

All 24 replays matched exact descriptors, hit and miss counts, and
fetched row counts on seeded 0%, 30%, and 100% hit traces in both
point and 64-probe modes. Physical pack and locator-file digests
matched before/after. Point CPU ratios 0.87–0.97; batches range
0.83–1.08. The modest miss-heavy batch was 1.07× elapsed and the
large 30%-hit batch 1.08× CPU, each four of six higher.

Keep this as a promising retained-memory diagnostic, not a default.
The stock arm shares the instrumented bounds helper. Next compare
the exact owner executable, a placebo and an offset-sentinel
layout that removes the compact calculation's boundary branch.
