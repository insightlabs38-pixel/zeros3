# MA3868: CAR output copy and derived index digest borrow are separate

Actual native CAR1/CAR2 synthetic geometry and mixed CID versions,
identity exclusion, ties and prefix-cap fallback passed normal and
race. On wide index-hot whole output, CID append-only allocated
797,016→710,952 bytes (CAR1) and 809,368→723,288 (CAR2), with 3,074
fewer allocation events in both, across every paired round. The
short late clip only saved 112 bytes. Median elapsed favored append
but isolated paired timing won only two of five whole comparisons.

Index digest borrowing saves roughly 49 KB and 1,746 allocation
events for the 1,800-row mixed index. At five prefixes, median index
construction was 10% slower in the sorted-only codec and 8% faster
in the multihash codec. The 65-prefix fallback did not save allocations.
Do not select the digest-borrow arm. MA3876 separately prices sorting
and array ownership and MA3888 stages only the output append path.
No new wire or format claim.
