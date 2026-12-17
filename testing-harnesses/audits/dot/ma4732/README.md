# MA4732 complete: conservative indexed offload metadata lookup

Standalone, one-stamp patch against DF121/122
`fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`. The candidate selects lookup
only when an eligible live pack has at least 32 Ki distinct records and
the number of live manifest digests is at most 1/64 of that pack's
record count. It does not sum counts across potentially overlapping
packs. Persisted sparse batches use the batched locator; small or
denser cases keep the binary sweep where appropriate.

The real persisted fixture kept identical manifest classifications
with 1, 513 and 1,025 digests, exercising single lookup, batched
lookup and sweep fallback. Six groups passed normally and under race,
including signed reads, four offload crash cuts and cold inline
metadata. Two retire-all controls, both Linux builds and the exact
reverse patch passed. No change to the on-disk or wire format.

MA4720's 135–141 ms to 3.1 ms result was a classification-only
measurement at 1,025 digests, which this conservative guard does
not select on that fixture. Do not attribute that number to the clean
patch or to full offload. Repeated end-to-end timing in the selected
region is still needed before recommending adoption.
