# MA1625: reuse oversized manifest bytes across publication fallback

Pinned engine: DF73/74 `6a060cad098a2347326645d02fff33bf072a0d93`,
blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.

When an encoded manifest exceeds the segment limit, the transaction
path discards those bytes and serializes the same manifest again.
The segment-ingest fallback can repeat serialization and hashing as
well. Carry the original bytes into the same durable file writer.
The manifest hash is still over the exact encoded bytes, and the
file, segment and journal barriers are unchanged.

Median allocated bytes per signed COPY (five copies per cell):

| File-backed manifest | Split mode base -> trial | Transaction mode base -> trial |
|---|---:|---:|
| JSON | 1,629,088 -> 1,629,088 | 1,812,328 -> 1,631,688 |
| Compact binary | 1,430,232 -> 1,430,232 | 1,506,880 -> 1,433,152 |

Transaction file spills saved 10.0% (JSON) and 4.9% (compact) on
these valid fixtures. Inline controls matched measured allocations
exactly; CPU did not improve consistently. The two arms each ran
8 signed PUTs, 40 signed COPYs, and 48 exact signed ranges after
reopen, with manifest storage location and exact SHA verified.
The existing single-barrier check passed in both publication modes.
