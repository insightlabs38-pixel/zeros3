# LR815: local bases for persisted locator bucket starts

[Tidehunter (PVLDB 2026), §4.2](https://www.vldb.org/pvldb/vol19/p3786-zablotchi.pdf)
uses uniformly distributed cryptographic keys to predict nearby
physical records, retaining exact key checks. ZeroS3 already has
exact prefix buckets and 16-bit fingerprints. Replacing those
with approximate interpolation would discard useful checks.
Instead exploit the small number of rows across nearby buckets:
one absolute uint32 base plus 16 cumulative uint8 endpoints.

A hosted model reconstructs every original bucket span, across
32,768 to 4,194,304 rows and uniform, paired, short duplicate
bursts, and a hot repeated-key control. A run with any 16-bucket
window larger than 255 retains the exact dense representation.
Digest/fingerprint bits, row order, and disk layout do not change.

At 1,048,576 rows with uniform, pair or short bursts, boundary
storage falls from 1,048,580 to 327,680 B; fingerprints plus
bounds fall from ~3.15 MB to ~2.42 MB. At four times scale,
the corresponding saving is ~2.88 MB. Dense fallback preserves
all four hot overflow controls; there is no saving in them.
The 32-bucket variant saved only 32 KiB more at 1M rows and
approached overflow at larger scales. Keep 16 as the native
experiment, not yet an engine recommendation. No I/O or CPU
claim: reconstructing a base and delta adds work per index probe.
