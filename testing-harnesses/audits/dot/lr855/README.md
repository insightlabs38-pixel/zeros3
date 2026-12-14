# LR855 · Where one checked history scan can serve several descriptions

Model adjacent same-key retained requests within one checked history
generation. All 3,840 cases preserved exact reply order, first match
and all-or-nothing response overflow. Clustered lookups used 11% of
stock record visits, generation changes 50%, mixed 71%; distinct and
interleaved keys had no reduction. Under early overflow a bounded
group can prepare versions that never get a response.

Do not add an automatic live group path from this model. It assumes an
explicit same-generation result and does not measure workload frequency,
manifest I/O, allocation, wire time or cancellation. The ordinary
one-version projection proceeds independently. Reuse the earlier
[typed describe work](../ma2538/README.md) rather than repeating its
query-string benchmark.
