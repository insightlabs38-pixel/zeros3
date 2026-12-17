# MA4726: measure exact local record adjacency before proposing larger reads

Inspect immutable hot raw record ranges of real fork-source manifests
at three bounded span caps. Cover medium/large random, text, repeated
and small object layouts. Permit a planned grouping only when the
same pack's next record is exactly adjacent and fits the cap; leave
all other records in the ordinary fallback count. Check all object
bytes through the unmodified engine. This measures possible request
geometry only, not actual batched reads, timing, concurrency, physical
I/O or any change to existing checksum or fallback semantics.
