# MA4572: test bounded digest-only manifest batching, without publishing a protocol
DF120 locates manifests by journal-recorded UUID and digest but has no
lengths at the client. Test an isolated signed loopback protocol: at most
32 descriptors, 8 MiB per reply frame and 16 MiB in total, explicit
per-row fallback and exact digest + UUID verification. Compare real
file-backed native manifest responses against point fetches, including
missing rows, sparse large rows, and non-binary JSON compatibility.
No engine change, negotiation/default, repair publication, or WAN claim.
