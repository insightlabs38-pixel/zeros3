# MA2070: borrow one already verified dictionary span

Follow-up to MA2067, against the same pristine DF80/81 base
`4074ce8cc838b1dfee37962979978d1adcefa1ea`. This patch includes the
MA2067 exact-size fallback. Engine blob `429b5afa7c2396f2c33ccc285ad4aeccf4ee38bb`.

A single dictionary segment inside one pinned CAS piece can be a bounded
read-only view over the original verified data instead of a new 32 KiB
copy. Both paths use the same piece/span fetch and verification helpers.
The view is consumed immediately by the decoder and never inserted into a
new cache. Cross-piece, nested and traced reads use the original copy
path, preserving detailed trace ordering. No format, source hash proof,
or authority validation is relaxed. Reviewed producer closure digests did
not change when the source stamp was regenerated.

The MA2069 applicability probe found 71/140 verified one-span cases.
The targeted native view fixture reads the exact bytes, proves the
returned capacity is bounded, and measures zero intermediate allocations
instead of one. This is not by itself evidence of a signed service win;
MA2072 tests the signed workload separately.

Qualification: all 144 encoder/layout digests unchanged; 54 signed
responses through reclaim/reopen, four focused tests, three race tests
and both Linux canonical builds passed. The portable script also staged
the exact candidate blob from pristine source.
