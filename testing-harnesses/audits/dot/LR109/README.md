# LR109: reuse base-read storage without weakening verification

Thin archive verification re-reads each base chunk and checks both
digest and observed logical length. A normal read returns bytes that
the verifier immediately discards. Compare bounded returned-byte
scratch, discard-only length proof, and their hybrid before selecting
an implementation. The applicable unit is one serial verification.

| Native thin verify, pinned P4 | Existing ms / MB | Owned returned bytes | Discard/length | Hybrid |
|---|---:|---:|---:|---:|
| Loose only | 14.51 / 13.51 | 9.90 / 2.06 | 10.41 / 1.82 | 9.67 / 1.82 |
| 80 raw packed | 12.92 / 13.48 | 9.24 / 2.03 | 11.64 / 10.75 | 9.49 / 2.24 |
| 36 DEFLATE + 44 raw | 15.32 / 14.10 | 11.52 / 2.52 | 13.91 / 11.39 | 11.60 / 2.79 |
| 36 blocked + 44 raw | 20.85 / 15.99 | 22.38 / 2.53 | 22.08 / 2.82 | 22.67 / 2.45 |

Six rotated repetitions. P2 repeated the allocation reductions;
blocked wall was 25.06 → 22.55 ms, so the P4 blocked regression did
not replicate. Cryptographic and logical length checks stay exact.
Unchanged thin format, reference counts, and CAS copy rank. The
alternative fallbacks invoke the original verified virtual read on a
physical miss. Eight actually retired chunks reconstructed in the
authority fixture and rejected wrong lengths under every variant.

Discard-only helps loose proofs and established blocked paths, but
existing proof scratch is capped at 128 KiB and many raw records fall
outside it. The operation's existing returned-byte scratch can be
bounded at 256 KiB per buffer and works without a new length-proof
API. Take that simpler route first in MA172. Do not assume disk or
network byte reduction. The failed early codec control confirms that a
cold tier may select a different coder from a requested blocked one;
the main receipts verify the actual codec counts using warm packs.
