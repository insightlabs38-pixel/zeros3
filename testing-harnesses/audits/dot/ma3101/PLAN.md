# MA3101 · Preserve the already-known archival digest

A prepared live object root converts the trusted fixed-size manifest
digest to text for the wire payload, then the in-memory history
planner decodes that same value. Benchmark direct use of the typed
digest, and preserve the exact wire payload and decode checks for
replay. Separately test reuse of the scoped history string for
repeated keys after the independent lean-key experiment. Reports,
failed conditions, retained versions, and reopened bodies must match.
Quantify the digest-only and repeated-key gains against unchanged
controls before deciding whether either is worth a clean patch.
