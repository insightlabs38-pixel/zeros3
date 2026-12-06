# MA192: Bound exact pack read-back scratch
**Selected.** The raw pack verifier used to allocate both an entire expected
index and a same-size read-back buffer. It now compares the index in
32 KiB windows after the same canonical layout validation. Segment
sealing borrows the immutable index it has already assembled. Other
writers regenerate only the current expected window. Header, index,
footer, raw record headers and every payload digest remain checked.

| 32,768 rows, tmpfs | P | Allocated MiB before → after | Elapsed median range, ms |
|---|---:|---:|---:|
| Seal including proof | 2 | 10.41 → 7.19 | 18.2–21.5 → 15.4–17.8 |
| Seal including proof | 4 | 11.43 → 8.21 | 14.9–19.4 → 13.5–14.2 |
| Verifier only, regenerated index | 2 | 8.77 → 5.59 | 15.9–16.1 → 12.9–13.7 |
| Verifier only, regenerated index | 4 | 9.79 → 6.60 | 11.7–12.6 → 8.3–10.1 |

Two labels per build, rotated base/candidate/candidate/base, six timing
samples per seal label and nine for verification. Within each panel
all digests match. At 4,096 rows, seals save about 0.375 MiB; elapsed
times vary more. At 128 rows, the generic proof is essentially flat.
Input packs are generated raw 512-byte records, not a service workload.
A large index is compared using more reads, around 53 instead of one
for 32,768 rows; the post-write tmpfs timings do not imply the same
result under cold or remote I/O.

The independent verifier recomputes the pack's SHA. The selected verifier
accepts canonical rows across the 630/631 comparison boundary and rejects
different expected rows or digest identities. Standalone and focused
native checks are in [reproduction](REPRODUCE.md).
