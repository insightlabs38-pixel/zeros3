# MA221: Guard a faster exact digest sort for big bundle inventories

**EFFECTIVE for large plans.** In-place first-12-bit partitioning
preserves exact SHA-256 order because each bucket is sorted using the
full key. Fall through to the original sort below 32,768 rows, when
an order sample is ascending or descending, or when any bucket
would exceed one-third of the input. A separate partition worker
keeps its ~32 KiB counter workspace off the common small path.
No wire, proof, limit, deduplication, or lifecycle change.

| Final-arm native full verification (65,536 occurrences) | Paired wall / stock |
|---|---:|
| All unique | .854× |
| Repeated prefix | .855× |
| Repeated suffix | .897× |
| Near half-repeated prefix | .874× |

96 exact native parses total across the initial and split-worker
panels; every successful read checked inventory counts and native
payload and bundle digests. Heap stayed effectively the same
(all-unique 28.63 MB), consistent with removing comparison work
rather than eliminating resident descriptors. These are in-process
verified reader results on controlled payloads, not total import or
WAN reproduction. LR144 supplies the broader sort-only guards and
the important unguarded-reverse negative result.

Exact standalone build/vet and zero-fuzz application passed.
Focused native race tests include accepted and refused full/delta
fixtures, crash staging, changes-only, DF45 producer identity and
eight separate 49,152-occurrence native bundle proofs. Contradiction
classification remains unchanged; unstable equal-key ordering may
change which lengths are shown for multiply inconsistent records.

Exact selected source SHA-256: b957ba9bf65d68e665d04f2eb31f1b56aa8e16756cad7011f366475023adb003.
