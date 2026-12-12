# DF81 remote audit handoff

Baseline: 4074ce8cc838b1dfee37962979978d1adcefa1ea. Artifacts are maintained on audit/dot; no changes to the other branches. These are replay-tested audit patches, not merges.

For the current integrated source, use [MA2234](ma2234/README.md): one patch for the earlier serving/offload changes, sparse manifest lookup on persisted locators, and direct read-index construction. For the same tested changes plus the verified <=2 MiB singleton upload-buffer path, use [MA2239](ma2239/README.md). Small multi-pack bundles remain separate.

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

## Offload follow-through
- [MA2217](ma2217/README.md): pass binary liveness directly; standalone alternative.
- [MA2218](ma2218/README.md): add an ordered raw digest observer. Exact plans and actual verified publication kept the same groups and output bytes in the companion MA2215/16 experiments.
- [MA2223 integrated patch](ma2223/df81-remote-serving-and-offload.patch) is the tested five-change portfolio: 14 focused, 13 race, 284 measured signed responses in each suite, producer identity, Linux amd64/arm64. Use it rather than trying to stack independently restamped patches.
- MA2220 direct manifest lookup remains an experiment. MA2221 persisted locator memo is promising only with actual reuse; a unique-content control must precede a policy decision. MA2222 ownership bookkeeping alternatives did not pay off.

Larger MA2219 holdout: 192 keys per store, shared versions and snapshot, exact ordered plans; combined planning allocation dropped 37–39% and paired wall 32–33%. No upload-speed claim.


The MA2234 suite passed 17 focused and 16 split race checks, with both Linux builds. In the write-index allocation split, direct fill alone cut temporary bytes 15.1% for blocked DEFLATE and 19.5% for LZRC, so the shared decoder was left alone.

MA2236 qualifies the separate <=2 MiB singleton upload buffer path. MA2235 locally supplied 75% fewer raw and 67% fewer LZRC bytes with identical verified origin contents and stub/sidecar hashes. The bounded small multi-pack variant is independently qualified in MA2240. Its wider singleton threshold remains experimental.

[MA2240](ma2240/README.md) is a standalone alternate patch from DF81 for bounded
multi-pack proofs. Seven focused checks, six race checks, both Linux builds.
Do not stack it on MA2239; it overlaps MA2239's singleton path. [MA2241](ma2241/README.md)
has real 4 MiB singleton threshold measurements, not a new default.
[MA2242](ma2242/README.md) ruled out per-manifest batched locator owner queries.

[MA2250](ma2250/README.md) is the qualified MA2240 alternative that also
avoids raw record scratch copies. Its pure builder allocations fell by about
80% on nginx/zstd (MA2246); full apply did not show a comparable latency win
(MA2243). The 2 MiB singleton bound remains. MA2247 measured the separate
4 MiB candidate's live buffer lifetime with the origin running in another
process and a deliberate retention control. Run
`python3 df81-bounded-summary.py` here to regenerate the paired summary
for proof thresholds, scratch, live heap and the separate exact sketch patch.

[MA2261](ma2261/README.md) qualifies one standalone patch for bounded 4 MiB
singletons, bounded small groups and direct raw record proof. It combines
the overlaps in MA2250 and MA2252 without stacking their generated source
stamps, and 192 signed 4 KiB responses were exact after reopen. The
[MA2256 memory-pressure check](ma2256/README.md) separately supports testing
the wider threshold in the medium-singleton workloads. [MA2260](ma2260/README.md)
ruled out the short-circuit/arena grouping shortcuts after actual dry planning.
