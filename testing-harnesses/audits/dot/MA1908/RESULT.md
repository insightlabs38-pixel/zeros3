# MA1908: Two vs four exact scalar chains on an independent SSA corpus

Pinned DF79, authentic Go compiler SSA tar, one runtime processor.
The MA47 contiguous loop is the control; compare a threshold sieve,
four chains, and two chains. Complete sketch and hashed source bytes
matched in all measured lanes and the independent partial-read checks.

| Source | MA47 / sieve / four / two CPU per call |
|---|---:|
| 4,151-byte unaligned input | 21.42 / 14.92 / 12.38 / 12.62 µs |
| ~1 MiB archive | 4.68 / 3.26 / 2.77 / 2.93 ms |
| Repetitive control | 11.46 / 11.80 / 10.82 / 11.10 ms |

Four rotated repeats. Four chains beat two on median CPU in each lane.
The sieve alone did not beat MA47 on the repetitive control, even
though it helped the authentic slice. This is why the clean candidate
keeps both the sieve and four chains for contiguous spans above its
existing microbenchmark threshold. No change to rank or format.
