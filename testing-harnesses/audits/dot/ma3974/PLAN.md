# MA3974: clean short-preimage namespace projection digest
Require the completed MA3962 native experiment. Keep the existing
SHA-256 domain, order, length varint and identical hints; use fixed
stack storage only when the complete preimage is guaranteed to
fit, leaving long-key allocation strategy unchanged. Exact
independent stock digest at empty, boundary and binary keys plus
full/short projection hints, signed replication, producer stamp,
ordinary/race, both Linux and exact inverse. Do not combine with
the separate sparse representation candidate.
