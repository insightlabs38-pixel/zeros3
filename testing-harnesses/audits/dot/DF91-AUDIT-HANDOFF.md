# Closed DF91 audit handoff

Read-only upstream: `9bbd2c9effb105864808a303958a8ee83587a633`,
engine `95cb6df0d13e450dc925e13f1a1676e4a137261c`. Publication is
only `audit/dot`. These are standalone research patches, not merges.

For the newer integrated DF92/93 owner, use the independently
qualified [MA2989 portfolio](ma2989/README.md) with the stats-walk correction and compact query, not the DF91 stamp.

| Use | Tested artifact | Evidence |
|---|---|---|
| **Preferred full qualified portfolio** | **[MA2965](ma2965/README.md)** | MA2952 plus validated legacy write scratch and validation-only parsing; one stamp, 17 normal and race groups, signed464 each and both builds. |
| Previous full portfolio | [MA2952](ma2952/README.md) | MA2946 plus compact completed reachability and incremental legacy read scratch; one stamp, 13 normal and race groups, signed464 each, both builds. |
| **Combined maint/size/proof package** | **[MA2946](ma2946/README.md)** | MA2943 plus wide reachability, scoped Copy/Restore and Repack scratch from one stamp; exact signed308 per normal/race, both builds. |
| Initial authority maintenance bundle | **[MA2931](ma2931/README.md)** | Single stamp for MA2923 plus deterministic close, proportional regroup and counted listing; 13 normal/race groups, signed304 per phase and both Linux builds. |
| Combined grouped authority | [MA2909](ma2909/README.md) | Core grouped bundle: fused seal, dedup, bounded raw/typed scratch and guard; 13 normal/race groups and both Linux builds. |
| Combined authority, reopen and suffix | [MA2923](ma2923/README.md) | Base grouped bundle on DF91, including the warm reopen and peer suffix fixes; 610 exact signed checks per normal/race and both builds. |
| Bundle with bounded reopen scratch | [MA2921](ma2921/README.md) | Qualified increment to MA2909; 5.7% less default warm reopen allocation, exact normal/race and both Linux builds. |
| Scoped local locator startup | [MA2884](ma2884/README.md) | Dense fence, exact descriptor reserve, buffered run open; combined normal/race and exact signed ext4 on DF91. |
| Grouped authority seal/index allocation | [MA2889](ma2889/README.md) | Separate bounded reservation; true 24,000 records, exact group bytes, signed and architecture checks. |
| Durable seal cost | [MA2897](ma2897/README.md) | Exact fused seal, 14% less paired durable wall and 69% less allocation vs reservation; normal/race/build qualified. |
| Prevent live-group rewrite churn | [MA2908](ma2908/README.md) | Eliminates repeated no-gain copies; exact stale reclaim, normal/race, cross-process and both Linux builds. |
| Read only new active authority bytes | [MA2919](ma2919/README.md) | Exact suffix refresh through native partial writes, truncation, rollover, signed/race and Linux builds. Separate current stamp. |
| Release grouped handles on Store.Close | [MA2927](ma2927/README.md) | Fixes retained descriptors, preserves independent readers, signed/race and Linux builds. Standalone stamp. |
| Mostly stale group reclaim | [MA2899](ma2899/README.md) | Bounded shared read scratch; exact native ext4 results, 16% less allocation in the applied benchmark. |
| Proportional legacy regroup | [MA2928](ma2928/README.md) | Eliminates empty migration index allocation with exact sparse/dense movement and tomb shadowing; incremental to MA2909. |
| Direct counted authority listing | [MA2929](ma2929/README.md) | 89–92% less allocation in the listing component; independent sorted roster, signed, race and Linux builds. |
| Large-roster reachability | [MA2938](ma2938/README.md) | Standalone fenced membership beyond MA2929; small roster stock, exact graph/race/build. |
| Same-tier Repack proof scratch | [MA2941](ma2941/README.md) | Standalone verified-pass change: 14–18% fewer whole-Repack allocated bytes raw/blocked; exact signed, race and architecture proofs. |
| Strict sealed zero-current validation | [MA2943](ma2943/README.md) | MA2931 plus CRC-only complete-zero victim validation; exact fallback, native/race/build. |
| Scoped Copy/Restore proof | [MA2940](ma2940/README.md) | Removes unused inventory listing, not closure validation. Exact depth-three delta and native normal/race/build; strongest large-inventory endpoint gain. |
| Incremental legacy retirement | [MA2948](ma2948/README.md) | MA2931 plus near-1 MiB temporary authority file blocks on two fixtures, exact abrupt-process restart and native/race/build. Not a power-loss claim. |
| Compact completed authority state | [MA2950](ma2950/README.md) | MA2938 plus typed success size/depth, stable cycle checks; exact alias, delta, graph, race and architecture. |
| Legacy read scratch | [MA2951](ma2951/README.md) | MA2948 plus 9.5–12.6% less full migration allocation, scoped ownership, exact signed144 and abrupt-restart/race/build. |
| Legacy multi-group write scratch | [MA2963](ma2963/README.md) | Standalone includes MA2951; exact normal/race/restart and Linux builds. 49% less wide regroup allocation in MA2961. Not in MA2952. |
| Legacy validation-only decode | [MA2962](ma2962/README.md) | Standalone includes MA2951; unchanged full validation, exact owning decode and normal/race/restart/Linux. Not in MA2952. |
| Additional typed reclaim scratch | [MA2911](ma2911/README.md) | 20% lower applied allocation beyond MA2899, exact proof and both Linux builds. Full or exact MA2899 increment. |
| Repeated authority history | [MA2896](ma2896/README.md) | Exact adjacent membership dedup, true group retirement/compaction, and signed/race checks. |

[Whole Repack confirmation](ma2953/README.md): MA2952 vs MA2931
allocated 16.9% less all-live and 8.9% less during 13→2 pack
replacements. Rewrite timing was near parity.

[Constrained legacy regroup](ma2958/README.md) is a separate
prototype, not in MA2952. At a 64 MiB Go soft limit, 16,384 wide
records used 63% less CPU and 40% less wall time; at 3 GiB it
regressed wall time 23%. Keep the default unchanged.

Do not stack the source-stamped combined patches. Regenerate one
stamp from the target and repeat the applicable proof when composing.
The group patches are independent of the locator patch.

Native ext4 restart: [MA2887](ma2887/README.md) confirmed warm
benefit, but cold page-cache elapsed time is variable. [MA2902](ma2902/README.md) holds a smaller default reader: allocation fell 11%, cold wall did not improve.
Format holds: [LR811](lr811/README.md) saves disk with slower point
lookups; [LR813](lr813/README.md) saves little group space;
[LR815](lr815/README.md) holds seal removal (2.6× requested startup bytes);
[LR814](lr814/README.md) shows discard only pays for clustered
expiry and current recovery cannot recognize intentional holes.
Native reclaim issue: [MA2906](ma2906/README.md) confirmed repeated
zero-gain copying of entirely live groups. The narrow guard is separate
and now qualifies independently in [MA2908](ma2908/README.md).

Worker hold: [MA2877](ma2877/README.md) improved startup wall but
some peer tail pairs worsened.

Follow-through: [MA2897](ma2897/README.md) qualifies fused durable
seals; [MA2899](ma2899/README.md) qualifies grouped reclaim scratch;
[MA2894](ma2894/README.md) holds direct replay versus the
already reserved baseline. [Verified recovery kit](recovery-pack-audit/README.md).
