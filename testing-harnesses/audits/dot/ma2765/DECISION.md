# Seal append-suffix refresh alone

Reapply to exact owner source with zero fuzz and official source
stamp, preserving all producer hashes. No unrelated group buffers,
compaction changes, index projections or new durable metadata.

Recheck all three MA2763 exact durable/location fingerprints and
every ordinary partial-append cut; run B9 grouped fault, concurrent
process and race checks, and both Linux builds. The signed holdout
uses production request handlers and actual 64-byte stored objects
under independent open writer/reader handles. Inspect three responses
per record update and the full store after reopen. No request latency
claim from the refresh-only timing. If crash-matrix results are
pre-existing distinct and bounded, preserve raw receipts and isolate
rather than silently dropping or claiming them.
