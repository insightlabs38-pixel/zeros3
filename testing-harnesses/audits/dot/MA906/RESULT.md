# MA906: exact derived index sort and sizing
Pristine DF64; isolated engine construction from CAR recipe refs, not signed latency. Both original index encodings match byte-for-byte on 8 cells (383/16,384 sections, two codecs, uniform/mixed CID widths and repeated digests), seven interleaved groups of five builds per arm. No format change.

- Owned in-place sort plus output capacity alone: CPU .443–.523 at 383 and .365–.398 at 16,384; allocated .408–.476 and .364–.423, respectively. This is the scoped change to qualify.
- Borrowing canonical SHA-256 digest without copy cut allocations, but time at 16,384 MultihashIndexSorted was 1.074/1.100 on uniform/mixed cases; in the mixed case the combined CPU ratio .403 did not improve on owned sizing .393. Hold borrowing.
- MA909 is the signed and race qualification of independent owned index sorting and exact sizing before proposing reuse. MA907 lazy-index only concerns body/header reads and remains separate.
