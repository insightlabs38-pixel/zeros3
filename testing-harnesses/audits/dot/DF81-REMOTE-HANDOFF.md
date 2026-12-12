# DF81 remote audit handoff

Baseline: 4074ce8cc838b1dfee37962979978d1adcefa1ea. Artifacts are maintained on audit/dot; no changes to the other branches. These are replay-tested audit patches, not merges.

## Qualified
- MA2193 compact read-index layout: 18% lower native backing and 81% lower parser allocations; 882 companion signed responses exact, mixed endpoint timing, no wire format or accounting change.
- MA2198 skip discarded whole-chunk span planning: 372 avoided parses per 12 full reads; 336 companion cold responses use identical ordered plans and origin bytes.
- MA2209 bound idle cache write scratch to four pages: wider fixture ~12% lower cold-fill allocation with identical persisted bytes, unchanged traffic and no global latency claim.
- MA2204 combines the first two with a single fresh source stamp. MA2213 combines all three, 11 focused, 10 race, 248 exact measured signed responses per run, and both Linux builds.

## Not selected
- MA2191 LRU shortcuts: isolated wins did not transfer reliably to signed replay.
- MA2194/MA2197 index parse sharing: genuine extra I/O avoided on some overlaps, but controls have similar latency noise. No synchronization policy change.
- MA2201 actual backing charges: the simple compact layout already moved budget overhead from about 22% to about 2%; exact charge introduced some replanning. No default change.
- MA2195/MA2205/MA2211 lean/narrow block tables: remove work, but decoder benefit did not transfer to LZRC; no shared decoder change.
- MA2202 use within-fill ENOENT: 74 to 6 opens, no latency win.
- MA2207/MA2208/MA2210/MA2212 cross-stub gap: no work reduction on authentic releases; on synthetic geometry it saves a GET but slowed wide reads under a shaped 100 Mbit/s link.

## Next cut
Measure offload planning work separately from upload and repay only demonstrated redundant allocations. Test any bundle-placement counterfactual as physical geometry before evaluating it as live I/O.
