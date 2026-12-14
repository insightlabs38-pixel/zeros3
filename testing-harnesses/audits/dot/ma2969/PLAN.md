# MA2969 · Distinguish redundant group lookup from repeat stats accounting

Fresh base: exact integrated DF92/93 source from MA2967.
`authRecordBytes` calls `agLookup` and then `agFrameBytes` for a
known digest. Both read the same index; the first already has the
deciding kind and length. Start with a narrow same-binary arm that
uses that returned location exactly once. Tombs still count zero;
the same legacy Stat fallback remains for unknown or failed
group lookup. This does not skip any chunk-health or body check.

Measure full `computeStats`, not just a lookup loop, in grouped
dense, mixed live/orphan, and legacy holdout inventories. Compare
global and prefix reports, fresh reopens and signed payloads.
Treat concurrent publication as honest point-in-time observations,
not a promise atomic across a whole stats scan. Keep the larger
idea of pricing all distinct authority records once in a scan
separate: DF93's list is fixed, but frame sizes and representations
can still change. No reuse of DF92's names-only discovery as proof.
