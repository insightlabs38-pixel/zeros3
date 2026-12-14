# MA2869 — Default-million-record holdout for the sealed dense fence

The earlier 4,096-by-four native check explicitly seeded runs below the
default spill threshold, which models pack count but not a natural
default inventory. Build 4,352 true V2 packs with 256 records each
(1,114,112 distinct records). Let the ordinary writable reload create
persisted runs above the untouched 1,048,576-record threshold.

Then compare exact sealed source with the current gate disabled/enabled
for seven AB/BA read-only full-open pairs. Observe untouched on-disk pack
bytes, actual run coverage, deep verify and signed object ranges. Do not
substitute manually generated locator files or claim cold-device latency.
