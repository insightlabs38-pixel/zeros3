# MA2621: separate alias wire reduction from head-of-line waiting

Compare an alternative to the strict MA2619 admission gate.
Use a bounded shared ring of earlier plans whose verified body
identity is already known. If an earlier matching index is
unsettled according to this plan's epoch, defer only that
alias's independent authorization/export to its own ordered
finish. If earlier descriptors have not arrived, speculate
as stock; no waiting, no cross-key reuse and no correctness
dependence on a hit. Test on the same actual source wire
holdout in nine rounds plus native ordered, conflict and
legacy tests. Do not claim deterministic deduplication.

The analogy to [PD3, NSDI 2026](https://www.usenix.org/system/files/nsdi26-sankhe.pdf)
is only its bounded bookkeeping for known in-flight keys, not
sharing content across authenticated operations. [Keren et al.,
NSDI 2026](https://www.usenix.org/system/files/nsdi26-keren.pdf)
distinguish latency spent waiting for delayed hits from miss
counts. Apply the same measurement discipline here: count
actual source wire and time independent work separately.

Four focused and four race groups passed; all 36 signed
alias arms retained exact bodies, order, history and stats.
With seeded bases, five of nine width-four runs matched
serial's 17,004 source bytes; the others used 22,404 or
27,804, below stock width-four's 33,204. Fresh-destination
width four used 3–6 control exports (median 4, stock 6).
Local median seeded wall 11.1 ms vs 13.5 serial with overlap.
Separate slow-head overlap and variant choice remain open;
this is not deterministic deduplication.
