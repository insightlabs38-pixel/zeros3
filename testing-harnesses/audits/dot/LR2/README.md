# LR2: compressed pack index is workload-specific; skip Elias–Fano

**Verdict: NEGATIVE_WITH_EVIDENCE for Elias–Fano over a simpler offset code.**
**Promising only for dense small-record packs:** avoid opening a general pack-v2 project for this alone.

Read the full [partitioned Elias–Fano paper](https://pages.di.unipi.it/rossano/assets/pdf/papers/SIGIR14.pdf) and
[Quasi-Succinct Indices](https://vigna.di.unimi.it/ftp/papers/QuasiSuccinctIndices.pdf). Transfer the idea to physical pack
geometry, not digests: remove the constant minimum stride, compress cumulative offsets, and infer stored length from the
next offset. Retain the exact digest, codec, reconstructed lengths, record bytes and checksum. Tested at the Q1 engine pin.

| Input | Native pack | Fixed block (FOR/affine) | Elias–Fano/affine |
|---|---:|---:|---:|
| Native CDC, DEFLATE, 50 rows | 1,374,625 B | 1,373,954 B (−0.049%) | 1,373,934 B (−0.050%) |
| Native raw 256-byte slices, 17,159 rows | 6,039,838 B | 5,750,863 B (−4.78%) | 5,750,863 B (−4.78%) |
| Generated clustered lengths, 32,768 rows | 301,441,754 B | −0.160% | −0.167% |
| Generated sparse large outliers, 32,768 rows | 44,707,006 B | −1.086% | −1.137% |

Looking only at the index overstates the benefit: both native packs saved roughly 26–32% of index bytes,
but the typical larger CDC/DEFLATE records made those savings almost irrelevant to whole-pack space. The flat32 baseline
saved 3.69% for the native small slices. It is not a single-extent point format: its adjacent offset requires another four-byte
read, a 78-byte contiguous fetch in this layout, or cached data. A not-yet-implemented 42-byte row adds an explicit 3-byte
stored-length field and could retain a single read; the same math estimates 2.84% whole-pack savings on the 256-byte slices.

For mixed rows, median warm random decode was 31.89 ns v1, 35.73 ns flat32, 43.54 ns FOR, 109.90 ns EF (five repetitions,
zero allocations). EF's whole-pack advantage over FOR was 20 bytes on the CDC pack and zero on raw slices. This misses the
frozen gate by a wide margin. The bounded geometry fetch model is not a pread count or a latency measurement.

## Next decision

Keep [runnable prototype](code/lr2_geometry_test.go), [size results](raw/bytes.tsv), [timings](raw/timing.tsv) and
[full-text notes](SOURCES.md). No engine patch. If production pack inventories show the small-record fraction warrants a
format change, test fixed/affine blocks or 42-byte rows on actual sealed segment layouts before tuning select.
Check proof/rebuild, ordinal guards, remote stubs and one-read cold access before proposing v2. Resume implementation coverage at MA3.
