# MA1248: guard sparse metadata lookup on the grouped binary offload path

Compose only MA1245's sparse lookup with the already qualified MA1191
grouped binary port. At most 4,096 manifest digests and at most one
manifest per 16 referenced chunk digests; above either bound retain
the existing full binary usage walk. A result lacking native tables
or backed by the incremental graph uses the full walk. Keep the same
post-walk pack snapshot, dictionary/open/gone exclusion, and existing
lookup ordering. Test both real persisted-locator profiles and exact
reports, signed replay, deep verification, producer identity and Linux
builds. Applications already using MA1191 can use the add-on; do not
stack MA1184 or MA1242 separately.
