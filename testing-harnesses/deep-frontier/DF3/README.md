# DF3. Shared representation and physical placement

Start at `0c3a8c2f484ddb0b4fe141239ca737ad7828d01d`. [Preregistration and corpus](PREREGISTRATION.md) · [Development checkpoints](CHECKPOINT.md)

## Objective and search

A retained root selects an exact representation. A selected representation can require other authority nodes and can directly pin immutable CAS records. Count the transitive union of both edge types once, together with historical and snapshot roots. Current authority choices, dependencies held outside the optimization scope, depth and read budgets constrain selection. Candidate creation, migration, carry writes, and read work are distinct charges. The objective prices allocation, modeled sparse and whole-read costs, and projected writes with independent weights.

Even a depth-one version is a weighted set cover in the general case. Each raw basis corresponds to a set of eligible targets, its activation price is paid once, and choosing an eligible reconstruction assigns each target to a purchased set. The real store adds alternatives with AND-dependencies, record sharing within and across objects, and a discontinuous allocation term. A small threshold oracle demonstrates the distinction. Three 1,000-byte records can outprice one 7,000-byte record when both stay loose. Allowing the small cohort to share one pack reverses the ranking.

DF3 reuses the existing `rgGraph` partitioning, local moves, arborescence start, multi-parent proposals, and exact oracle where the product of node choices fits the test budget. Joint placement merges partitions whose pack allocations can interact. The separately opt-in cohort exchange proposes switching several targets to a common compressed basis, then refines improving feasible starts. The comparison with ordinary global search uses the same candidate graph and the same placement objective.

The physical term prices already-packed and loose records separately, using complete record headers and indices, pack envelope overhead, and filesystem rounding. It includes a predicted pack rewrite charge. The model batches in digest order. Actual native finalization can order by locality and split tiers, and filesystem metadata adds allocation outside the model. These differences are visible in the paired estimate and closed-store measurements. No estimate substitutes for an actual native repack.

## Integration

- **Reusable engine code.** Native GF2 generation and exact dense or relative GF7 compilation accept manifests and bytes. The shared candidate describes the checked target, source and program digests, and exact per-frame record accesses. Original source records remain reachable even if the source object's own body changes. The planner retains bounded, deduplicated candidate bytes and time-local or similarity-discovered source proposals.
- **Callable opt-in policy.** `authority optimize -compiled-transforms` adds the new candidates to the existing CDC, XD, canonical, and structured candidates. `-joint-placement` prices allocation during search. `-cohort-exchange` enables the exploratory shared-basis moves with joint placement. `-pack-small` lets offline finalization pack a cohort below the stock size threshold when actual encoded space savings cover the stated rewrite price. `-migration-weight`, `-whole-read-weight` and `-whole-read-budget` expose the corresponding objective terms. The existing immutable staging, proof, publication, transfer and GC paths apply. The only compiled format capabilities are the previously versioned GF2 and GF7 capabilities.
- **Research drivers.** Fixed-epoch controls, single-state and repeated-retention experiments, same-closure repack comparisons, and signed trial orchestration are tests. The 24-object generator examines source activation and search behavior without standing in for independent releases. The exact allocation counterexample is a model test.
- **Residual boundaries.** The optimizer's compiled replay CPU coefficients are calibrated from prior DF1/DF2 replay, with signed trials reported independently. New and retained compiled choices use the same program- and source-record footprint per intersected frame and account for the frame replay tokens. Stock and reconstruction-locality placement use the existing native order heuristics. DF3 searches an allocation policy and representation graph together; it does not solve arbitrary placement permutations. Candidate-generation scratch writes are measured independently of planned publication and carry.

Related methods include weighted facility activation, exact enumeration for small partitions, and locality-aware packing. [Set Cover complexity](https://doi.org/10.1007/978-1-4684-2001-2_9) DF3's contribution is the engine-level overlap between previously separate exact compressed representations and the existing heterogeneous optimizer, with measured physical packing and lifetime costs.

## Known controls

The cmark pair reproduces the original loose-record effect. Stock dense GF7 uses 344,064 B and stock relative GF7 uses 368,640 B. The physical objective with stock placement chose dense despite relative's smaller sum of record payloads. The priced small-pack policy packed the existing relative closure without changing its authority and reduced it to 331,776 B after writing 51,958 B of pack data. In the initial native comparison, sequential choice then placement and joint choice reached the same allocation. The matched ordinary archive store used 339,968 B.

On four curl releases, the initial representation-stock, sequential-placement, and incumbent archive trials all published the same canonical/XD choices and used 6,463,488 B. Generating the additional candidates took about 37 seconds against 18 seconds for the incumbent under that run. The extra discovery cost is real even when representation selection is unchanged. The access-weighted native plan selects the measured DF2 fixed oldest relative closure at 7,360,512 B. It read the last release in a 124 ms median versus about 1,280 ms for the size-oriented archive choice. This point was already available through DF2’s fixed policy.

The four-release cmark archive point allocated 446,464 B with or without priced small packing. The storage-only stock, sequential, and joint optimizers all chose the same canonical/XD closure. The access-weighted run took a different point. It selected the existing 606,208 B oldest-relative frontier, with an 8.91 ms median whole read versus 159 ms for archive. On the pair, the packed relative plan took 7.17 ms versus 137 ms for archive, while also allocating 8,192 B less. The full cmark graph exceeded the exhaustive oracle cap. The reported fallback for the oracle lane is heuristic and provides no optimum claim.

On a 24-object deterministic mixed history, the tested native graph had 389 options. Its selected portfolio contained ordinary CDC, generic XD and GF2. Stock finalization used 761,856 B. The joint layout used 684,032 B, as did the same objective with cohort exchange disabled. Candidate generation took 0.73–0.83 s and search 0.003–0.012 s, with 14–16 MiB live heap at the optimizer's final measurement. The candidate selections were the same, so the 77,824 B difference belongs to placement. This graph exercises more than the small exact oracle, while its generated payloads limit generalization.

Holding the exact four-release curl relative closure fixed, native digest, locality and reconstruction-order repacks all allocated 7,368,704 B. Each wrote 7,321,152 B of pack data. Signed warm medians were approximately 124–126 ms whole, 2.91–2.97 ms for 4 KiB and 4.95–5.12 ms for 64 KiB. The three one-off cold probes ranged from 15.1 to 16.8 ms. The experiment provides no stable ordering advantage at this closure size.

## Retention and transition costs

The sequence starts from the same measured 7,360,512 B relative-oldest curl store. After releasing the first two names, an unchanged plan must retain the original anchor. The native replanner materializes the penultimate release as CDC and moves the latest GF7 target to that basis. Dropping the penultimate name makes the new anchor a private dependency of a single survivor. A subsequent decision can keep the smaller program plus anchor, or materialize the survivor.

| Strategy | Two survivors | One survivor | Disk writes across both transitions |
| --- | ---: | ---: | ---: |
| Keep the original choice | 6,979,584 B | 5,615,616 B | 12,546,048 B |
| Replan both states at zero write price | 4,734,976 B | 4,218,880 B | 91,222,016 B |
| Replan both states with a write price | 4,734,976 B | 4,218,880 B | 91,222,016 B |
| Wait until only one survivor remains | 6,979,584 B | 4,214,784 B | 39,702,528 B |

Both final policies materialized CDC and retired the now-unneeded source and program records. In preflight, the 0.20 write-price policy kept the newer compressed basis. Preflight priced a kept program as linearly distributed CAS reads and omitted replay CPU. The symmetric frame model prices the actual set of overlapping program and basis records plus their replay work, reversing that decision. The earlier receipt remains in the ledger. Deferral recovered essentially the same survivor size with 51,519,488 fewer disk-write bytes than two zero-price replans, at the price of holding 2,244,608 additional bytes during the two-survivor state. The preferred trajectory depends on how long that state lasts and the value assigned to writes. The observed optimizer IO includes reversible candidate generation, which can be costly even when a selected body stays in place. The offline search prices staged selection and pack rewrite, while the sequence experiment accounts for actual total writes. It does not infer a universal retirement time from these four releases.

## Independent results

The principal run used the corrected frozen engine at `db354441a9a96e96555c7bd81458ce593e2d73ad`. jq and libevent both passed the native pair and four-release trials, with signed whole and range checks, snapshot expiration, GC and attempted reoptimization. [Full primary receipts](results/confirmation.jsonl)

| Family | Retained versions | Policy | Full allocation | Median whole | Median 4 KiB | Median 64 KiB |
| --- | ---: | --- | ---: | ---: | ---: | ---: |
| jq | 2 | Archive | 1,519,616 B | 397.18 ms | 21.50 ms | 55.93 ms |
| jq | 2 | Joint size | 1,519,616 B | 392.80 ms | 21.53 ms | 55.56 ms |
| jq | 2 | Joint access | 1,716,224 B | 1.20 ms | 0.13 ms | 0.16 ms |
| jq | 4 | Archive | 1,716,224 B | 351.43 ms | 27.98 ms | 64.25 ms |
| jq | 4 | Joint size | 1,716,224 B | 349.79 ms | 28.05 ms | 63.74 ms |
| jq | 4 | Joint access | 2,256,896 B | 34.83 ms | 1.77 ms | 3.05 ms |
| libevent | 2 | Archive | 892,928 B | 212.72 ms | 19.50 ms | 46.57 ms |
| libevent | 2 | Joint size | 851,968 B | 20.90 ms | 2.32 ms | 4.00 ms |
| libevent | 2 | Joint access | 851,968 B | 19.91 ms | 2.12 ms | 3.81 ms |
| libevent | 4 | Archive | 1,011,712 B | 246.58 ms | 22.95 ms | 51.88 ms |
| libevent | 4 | Joint size | 1,011,712 B | 240.65 ms | 20.97 ms | 51.35 ms |
| libevent | 4 | Joint access | 1,236,992 B | 22.72 ms | 2.34 ms | 4.42 ms |

The jq access plan used direct CDC for the pair. With four releases it kept 1.6 and 1.7 as CDC and used 1.7 as the shared compressed basis for relative GF7 on 1.7.1 and 1.8.0. The archive-sized point used canonical recipes and native XD. The libevent pair selected one CDC basis and a relative target in both objectives and allocated 40,960 B less than archive. The four-release storage objective matched archive allocation and used canonical/XD. The access objective chose relative GF7 over the oldest basis for the last three releases.

| Family | Four-release policy | Visible | Snapshot held after prune | Snapshot dropped with current authority | Reoptimized survivor |
| --- | --- | ---: | ---: | ---: | ---: |
| jq | Archive | 1,716,224 B | 1,720,320 B | 1,638,400 B | 1,638,400 B |
| jq | Joint size | 1,716,224 B | 1,720,320 B | 1,638,400 B | 1,638,400 B |
| jq | Joint access | 2,256,896 B | 2,260,992 B | 1,667,072 B | 1,396,736 B |
| libevent | Archive | 1,011,712 B | 1,015,808 B | 929,792 B | 929,792 B |
| libevent | Joint size | 1,011,712 B | 1,015,808 B | 929,792 B | 782,336 B |
| libevent | Joint access | 1,236,992 B | 1,236,992 B | 1,003,520 B | 778,240 B |

The two-release joint searches matched exact native-catalog enumeration on the three tested placement and access objectives. The larger partitions exceeded the exact search cap, so full-history comparisons are measured frontiers within the generated portfolio and search policy. Search reports with zero exact partitions show a fallback result rather than a lower bound.

The fixed-policy controls used the same native compilers with the basis sequence fixed in advance. No fixed confirmation candidate was refused. The lowest-space fixed compiled jq policy was relative oldest at 4,276,224 B. The mixed jq result used 47% less allocation at the cost of a slower median whole read than that fixed policy. Against relative adjacent it used 53% less allocation with nearly the same whole median. In libevent, the access plan exactly reproduced fixed relative oldest's allocation. That part of the frontier belongs to the fixed policy.

| Fixed full-history control | jq allocation | jq median whole | libevent allocation | libevent median whole |
| --- | ---: | ---: | ---: | ---: |
| CDC | 4,399,104 B | 1.05 ms | 2,932,736 B | 0.44 ms |
| GF2 adjacent | 6,475,776 B | 5.61 ms | 4,038,656 B | 3.30 ms |
| Dense GF7 adjacent | 4,861,952 B | 38.51 ms | 2,662,400 B | 23.15 ms |
| Dense GF7 oldest | 4,317,184 B | 10.68 ms | 1,384,448 B | 23.87 ms |
| Dense GF7 periodic | 4,694,016 B | 38.04 ms | 2,027,520 B | 23.44 ms |
| Relative GF7 adjacent | 4,767,744 B | 34.97 ms | 2,551,808 B | 20.94 ms |
| Relative GF7 oldest | 4,276,224 B | 10.23 ms | 1,236,992 B | 22.02 ms |

Signed range samples and native allocation for the fixed choices are recorded separately. [Fixed-policy receipts](results/fixed-confirmation.jsonl)

The reverse run used independently downloaded, checksum-matched files and reproduced all 64 allocation cells exactly across the pair and four-release states. jq's mixed whole median was 34.72–34.83 ms and archive's was 351.43–353.62 ms. The mixed arm used 541–550 ms of process CPU per warm 44-request mix, against 8.89–8.95 CPU seconds for archive. Libevent's joint-size pair medians were 20.14–20.90 ms whole, against 212.27–212.72 ms for archive. The cold page-eviction and mixed signed maintenance probes are bounded controls. Use the raw observations for their scope and avoid extrapolating tail percentiles. [Reversed allocation and signed samples](results/confirm-reverse.jsonl) · [Service controls](results/service.jsonl)

At matched read weights, jq's incumbent archive candidate set used 1,740,800 B under stock or joint placement. The corresponding whole-read medians were 341.44 ms and 339.49 ms. Adding native compiled choices caused the change to the 2,256,896 B mixed portfolio. On the larger candidate set, both sequential read-weighted selection followed by placement and the same joint read objective with cohort exchange disabled selected the mixed portfolio and reproduced every allocation state. Their whole medians were 36.66 ms and 34.80 ms. The extra basis choice and portfolio mix account for this frontier point. The experiment provides no material extra gain from joint search over sequential placement at those weights.

The layout estimate is useful for ranking, with a separate store-level accounting residual. For example, jq's mixed graph predicted 2,224,816 B, with 2,256,896 B observed after native finalization. Keeping the estimate and observation separate avoids attributing namespace, filesystem, or pack-order effects to the representation codec.

The matched libevent incumbent held 1,040,384 B with stock placement and 1,024,000 B with the joint physical policy. Its whole medians were 233.90 ms and 237.61 ms. Sequential placement and joint search without cohort moves both reproduced the 1,236,992 B relative-oldest result, with whole medians of 21.92 ms and 22.55 ms. The matched experiments therefore separate the encoding menu from the layout and search effects. [Read-weighted controls](results/read-matched.jsonl)

## Decision

Integrate reusable compressed candidate formation and the opt-in allocation-aware planner and small-pack finalizer. The mixed jq result comes from expanding the representation portfolio and selecting a shared intermediate basis. The libevent pair and cmark loose-record case show why measured placement matters. The full-history storage-only archive frontier remained competitive on every measured release family. At matched read weights, sequential placement reached the same compiled portfolios and physical allocation as joint search. Cohort exchange remains a separately toggled research option because it showed no material incremental benefit here.

Retirement changes the economics even when the representation and frame format stay exact. The curl sequence shows a concrete anchor replacement, a conversion to CDC, and a case where deferring the first rewrite preserved the same final endpoint for roughly 51.5 MB fewer writes. Projected staged and carry bytes are useful inside the optimizer. Reversible compiler scratch, partial pack reuse, and the duration of each retention state remain important costs outside that single-state selection. The native placement policy tests actual encoded small cohorts and projected pack allocation. Arbitrary pack permutations and globally optimal transition schedules remain unsolved.

The tested production formats and normal defaults are preserved through the existing feature fence and publication paths. Focused race tests exercised direct publication and survivor reoptimization, GF7 publication cuts and capability negotiation, unusual and oversized exact frames, snapshot repair, and digest-scoped recovery.

[Final verification receipt](results/verification.txt)
