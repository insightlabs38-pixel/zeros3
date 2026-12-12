# MA2295: wider offline windows did not justify a change
This is the bounded transfer of the ByteTier batching idea in LR707, not a new WAL or queue. Double the maximum record count only for offline-sized windows under 128 KiB, positive additional records <=4 KiB, and no checkpoint or foreground-fanout callback. Actual stage output remained exact in 108 measured packs and 108 matching warm-ups; codec counts and physical digests matched. Go 1.27, immutable DF82/83 engine.

| Case | Prepared windows stock / candidate | Candidate process CPU vs stocks | Allocated bytes vs stocks |
|---|---:|---:|---:|
| Small preset | 12 / 6 | .969 / .967 | 1.000 / 1.000 |
| JSON + release TAR | 15 / 9 | .914 / 1.017 | 1.000 / 1.000 |
| Larger records only | 3 / 3 | .989 / .977 | 1.000 / .994 |
| Serial direct control | 0 / 0 | .943 / 1.045 | 1.000 / 1.000 |

Nine rotated A/B/A rounds each. The wider windows did the intended scheduling work, but removing that scheduling did not produce a useful stage-allocation lead, and CPU leverage was small or inconsistent. Do not change the default or stretch foreground checkpoint windows. Run bash ma2295/run.sh, then python3 run-tools/summarize-paired.py ma2295/raw/native.log --metrics cpu,alloc,windows --invariant digest,preset,deflate,stored.
