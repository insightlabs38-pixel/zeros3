# MA3974: independently qualified short namespace hint preimage

Bound stack storage to the complete prefix, namespace boundary,
length varint, short key and identity digest. The old growable
construction handles all longer keys. Exact stock digest relation
holds for empty, varint boundaries and binary keys. Native
full-width hint bytes and existing short hints, randomized
projection and signed replication matched ordinary/race.

Four ordinary, three race, one producer stamp, both Linux
architectures and exact forward/inverse. No wire, proof, token
or scope change. [MA3962](../ma3962/README.md) measured a separate
8,192-row short-key query: 4.92 MB → 1.25 MB allocation and exact
same wire. This patch excludes the separately qualified projection
sparse representation; MA3980 tests their interaction from pristine
under one producer stamp.
