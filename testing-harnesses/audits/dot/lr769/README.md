# LR769: reuse the existing publication suffix before adding new state

[XLL, NSDI 2026](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
shares one authoritative log across Raft and an LSM instead
of writing both payload logs. Its recovery and garbage
collection distinguish committed durable progress from an
in-memory applied watermark. ZeroS3 already separates CAS data
from its namespace journal; we do not import XLL's Raft
write-amplification numbers or its prefix-consistency assumptions.

Test whether the existing ZeroS3 journal bytes can supply
exact recent same-key evidence even after history is pruned.
Compare scanning separately for 32 observed keys versus a
single scan that assigns the same results to all 32. Check
JSON and both compact settings, unrelated keys, a pruned
key, and a different live key. Use the stock parser and
verify the exact final byte offset and sequence; an incomplete
or oversized span is unknown, not a clean proof.

This is a test-only lower bound on recovery reads, not a wire
change. A production token would have to bind the store
epoch, key and verified boundary; loss of the relevant journal
range must invalidate it. The proof cannot be used after a
concurrent journal advance unless publication validates the
same tail under its existing lock or rechecks the added suffix.
The experiment does not introduce such a lock or authorize retry.

All 15 repeats matched. A single warm buffered-reader scan
used two reads vs 64 and returned 20.8–60.7 KB vs
0.665–1.94 MB for 32 independent scans of the same 182 records.
It found the two exact keys after one key's history was pruned;
all other requested keys were clear. Oversize was refused before
reading and the clipped suffix did not validate. This is reader
traffic on one captured local suffix, not physical I/O or total
retry time. An ordered mutation group can also have admitted but
not-yet-persisted changes; a future production check must account
for that group's namespace overlay before treating the scan as a
publication fence.
