# MA4586: two offload-index changes rebased and qualified together

Standalone DF119/120 patch: verified same-key flight sharing
(MA4546) plus wire-backed compact ownership and corrected charge
(MA4554). With a real 768-record index and 24 deliberately overlapping
readers, the instrumented composed version did one source read
(135,184 bytes), normal and race. An unrelated key progressed and
a transient failed leader still let its follower retry successfully.
The ordinary clean binary's displayed zero counts are uninstrumented
placeholders, not an observed drop to zero.

The fresh compact budget, fixed/mixed proof lookups and full signed
offload replays were exact in ordinary/race. Fixed-width pressure
kept 248 indexes at the same wire-only 33,525,632 backing bytes;
the mixed charge included its 6,144-byte locator. The patch has
one producer stamp, exact inverse, and both Linux build receipts.
No format change, cache policy beyond actual locator accounting,
WAN timing, or new default. No speculative-range or backup patch included.
