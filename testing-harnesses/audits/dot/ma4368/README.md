# MA4368: keep authenticating the whole node, only retain requested rows

Real SQLite range reads across overflow pages. Scoped parser
keeps the same whole-node validation, and uses stock materialization
for half or more of a node. Exact local output in ordinary/race.

Ninety-six reads of 8 or 19 bytes allocated 0.945→0.654 MB (−31%);
two-node straddling 12 bytes allocated 2.263→1.682 MB (−26%).
A 40 KiB range moved 8.115→7.875 MB. No I/O reduction,
HTTP latency or default claim. MA4380 composes the verified
body-clipping artifact with this separate node-width factor.
