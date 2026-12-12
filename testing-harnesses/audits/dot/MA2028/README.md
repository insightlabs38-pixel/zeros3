# MA2028: bypass repeated roster scans during eviction
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Test-only
all-file recency list separate from the descriptor cap. Stock and
indexed agree on kept objects, exact sampled pages, exclusions, open
descriptor scope, old untracked file fallback and charged bytes.

| Tracked ext4 files | Stock median burst | Indexed median burst |
| --- | ---: | ---: |
| 64 | 160 µs | 138 µs |
| 512 | 3.00 ms | 2.42 ms |
| 4096 | 86.11 ms | 16.31 ms |

Burst retires about half of tracked objects. These two rotated pairs
are eviction-only wall times; both arms maintain the extra list during
setup here. MA2032 isolates warm-hit cost with the list disabled in
stock. At 64 files on 16,384 repeated real reads, two candidate pairs
lost (~11–13%) and one won. At 2,048 files directions were mixed;
large baseline outlier means no serving gain claim. Do not use
the always-on list version as the default. MA2035 is a thresholded
alternative that keeps the small roster on a scan.
