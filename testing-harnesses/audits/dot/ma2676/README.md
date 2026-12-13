# MA2676: combine the three bounded-memory candidates

Base is the validated MA2667 overlay on integrated DF89/DF90, engine
`40d7acc3f55b9286b34db09e0e532ff48fba8462`. Apply
`df89-df90-bounded-memory-addon.patch` with zero fuzz to that exact
engine, not directly to the owner branch's unpatched engine.

Included, in order:
- MA2669: remember restored digests only within the lookahead window.
- MA2668: skip unused raw bundle decode buffers and defer error labels.
- MA2672: reuse one bounded hash buffer per snapshot catalog scan.

Reapplying the addon reproduced candidate engine
`54f01f573f2c01c3208f668510d04d474c40e26a` byte for byte. Producer
closure digests did not change when regenerating the source stamp/map.
No default protocol, binary format, witness timing, or SHA verification
rules changed. MA2674 (projection banks) and MA2675 (page pack prototype)
are deliberately not included.

The additional churn holdout used 21 snapshots, 189 page references,
and 174 distinct pages. Four concurrent independent scans matched
the exact stock proof, including all page callbacks. Existing integrated
snapshot, restore, bundle, point-sync and remote-lifecycle controls are
also covered. Independent performance findings are in the individual
MA reports; this bundle does not claim additive memory or clock gains.

**Qualification:** 15 focused and nine race groups passed. The race
holdout also verified every page, with 231 references and 195 distinct
pages in that run's keyed layout. Producer identity and CGO-free Linux
amd64/arm64 builds passed. No whole-suite claim.
