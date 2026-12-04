# F18 frontier index

A research handoff, not a development plan: it authorizes nothing (no DF32). Built from the F15-F18 IDEAS and
FINDINGS ledgers, the open items of F14's DEVELOPMENT_QUEUE and the handoffs of DF28-DF31 at source `48f26a3`. The
original ledgers stay as they are; rows here cite their stable IDs. `FRONTIER_QUEUE.tsv` holds every row (37) with
state, evidence level, headroom, uncertainty, feasibility, expected value, resource class, dependencies, minimum next
experiment, validation gate, migration concern and next action.

**Evidence levels.** VERIFIED: confirmed on frozen held-out inputs (F18: holdout or H2) or decode-verified on data not used for tuning.
MEASURED: real engine or prototype on one corpus (dev), not held out. HYPOTHESIS: mechanism argued, effect untested.
A HYPOTHESIS row is a question, never a recommendation. **Ranking:** expected value (impact x breadth) first,
discounted by uncertainty and cost; near-term rows need a measured effect and no format change.

## Inventory
Ideas by their own ledger status (PROMISING or PATCH_READY = positive; REFUTED = negative; PARTIAL, DEFERRED or
TRANSFERRED = partial; UNEXPLORED = untouched), and findings by count:

| source | ideas | positive | negative | partial | untouched | findings |
|---|---:|---:|---:|---:|---:|---:|
| F15 | 19 | 7 | 2 | 7 | 3 | 12 |
| F16 | 21 | 4 | 3 | 3 | 11 | 10 |
| F17 | 12 | 1 | 1 | 4 | 6 | 9 |
| F18 | 17 | 2 | 2 | 7 | 6 | 10 |
| F14 queue, DF28-DF31 handoffs | 11 open items: DF28 handoffs 1-2, DF31's 5 frontier items, F14 DF29.2 and DF31.1, F9-010/011, release evidence | - | - | - | - | - |

## High-value rows (ranked; queue ids in brackets)

**[N1] Store-copy identity (F8-002, rechecked as F18-006: still reproduces at 48f26a3).** Mechanism: a filesystem
copy of a remote-tier store does not know it is a copy; the original's prune and collect delete remote packs the copy
still references. Region: any store with a remote tier that is backed up by copying. Evidence: VERIFIED (real
binary, unchanged F8 reproducer, 2 of 6 objects lost). Dependency: owner decision on a remote retention floor.
Next experiment: none needed to establish it; gate F8 E2. Resource S-M. Migration: a copy epoch in REMOTE.json.

**[N2] Soft limit that follows the live heap (F18-001, F18-I001).** The CLI's 192 MiB soft limit sits below the
optimizer's heap, so offline optimize spends ~5x its planning CPU collecting garbage at identical plans.
Region: any store whose optimizer heap exceeds the limit (here 155-192 MB logical). Evidence: VERIFIED: dev 374 -> 67.5 CPU-s, frozen holdout 343.6 -> 63.1 CPU-s (no limit 59.4) at identical plans and bytes (H-1, H-2 PASS).
Patch: `patches/F18-001_adaptive_soft_limit.patch` on `48f26a3`, validated by H-1/H-2 (HOLDOUT.md). Resource S;
no format change. Open: whether `-max-memory-mib` is meant as a hard budget (then [D6]).

**[N9] Root-aware discovery (F18-010, F18-I017).** Under `-order newest` each key's newest version stays CDC, a root
that never adds depth, but discovery ranks bases by pairwise cost alone and never offers it to a hub version, so the
plan keeps a second root. Offering it as one extra candidate: -1.58% on the first holdout's whole store (37,072,896 vs 37,666,816 B; bcd-json -29%, vue-js -7.8%) at 1.08x optimize CPU, then confirmed by a rule frozen before a second split was fetched (H2 R2-3: three-js -3.81%, no family worse, CPU 1.04-1.11x); nothing on dev. VERIFIED. Region: keys with retained history
whose middle version is its neighbours' best base. Next: a fresh split with whole stores; then discovery that offers
every node certain to stay a root. Resource S; planner candidates only, no format change.

**[N3] One trial locality (F18-002, F18-I003, F18-I006).** Locality 32 alone gives the same bytes on dev at 0.61-0.64x CPU, but on the frozen holdout it costs +0.53% bytes at 0.60x (H-3 rule <= +0.5%: FAIL); the estimate-chosen locality per base keeps +0.49% at 0.80x (PASS, narrowly). MEASURED; not a default change as is. Next: a mixed rule (32, plus 0 for literal-heavy programs) gated at 0.5%. Resource S; planner default only.

**[D1] Sealed compressed journal history (F16-004, F16-I012, F15-I011, F17-I007).** The journal is 52% of a pruned
churned store at 524 B per mutation; a sealed segment format cut OT-1b stores by 75% (MEASURED, prototype). Owner
decision on history retention; journal format fence; M-L.

**[D2] Several dictionaries per cold pack (F17-001, F17-I001/I002/I011).** VERIFIED -2..-41% cold pack bytes
(decode-verified, holdout -3.8..-24.8% from assignment alone); blocked on a cheap assignment rule (F17-002 negative).
Next: probe-priced assignment (first 16 KiB). Pack format change; L.

**[D3] Per-object metadata for small objects (F16-001/002, F15-005, F16-I011).** ~850 B per version, 32-48% of
small-object stores (MEASURED); OT-1 stores 104-124 B/object. Next: engine-compatible single-chunk binary journal
record. Format change; L.

**[D4] Encoder-aware estimate (F18-I005).** Ranking by today's estimate loses 4.2% of the best trial bytes (14.8% on
ts-js) because it ignores the residual/demote transform; if a transformed-program entropy brings that under 1%,
estimate-first gating cuts optimize CPU to ~0.4x (F18-003). MEASURED cause; HYPOTHESIS remedy. M.

**[N6] Extra search start by depth-level enumeration (F18-004, F18-I008; F17-005, F17-I003).** On esb-elf (dev) the
engine keeps a plan 4.0% worse in its own objective than one a bounded enumeration finds (at most 4,096 selections
of the engine's own objective per partition of <= 8 nodes, then local search). It also lowers the whole dev store by 0.83%, but improves none of 34 holdout partitions and only rollup-node (-0.21%) on the frozen second holdout (H-7 and R2-2 FAIL): a real search defect in 2 of 12 version families, both native binaries. MEASURED. F17 saw the same class: the
per-partition oracle beat the default by 1-3% on jquery/vue at 8.6-26x CPU. Gate: no family worse, CPU <= 1.1x.
Resource S-M.

**[D5] Parallel candidate generation (F18-I013, DF28 handoff 1).** Planning uses ~1.2 of 4 cores once F18-001 is
removed; targets are independent until the search. HYPOTHESIS (wall up to ~3x); peak heap grows with workers ([D6]).

**[D8] Root coding headroom (F18-I016, F18-009).** Engine version-family stores are 1.2-3.2x a zstd `--patch-from`
chain. Root-only stores show why the root costs more: each family's newest version alone is 1.41x whole-file
`zstd -19` (summed over seven families) but 1.13x zstd on the same file cut into independent 64 KiB blocks, so the
root pays mostly for coding each CDC chunk on its own; priming each block with its predecessor's last 32 KiB recovers
33-53% of that gap in zstd. The root is 26-66% of each family's gap. MEASURED (controls; the engine change is not
built). Next: a chained root record, with its random-read cost. Codec fence; M.

**[L1] Write-time reverse deltas (F18-I010, F18-008).** Newest-anchored same-key bases alone keep the default's
bytes on the whole dev and holdout stores (99.4%; -0.22%) but lose 31% on one holdout family, and the model's
newest-root optimum is up to 8.6% above unconstrained (H-6 FAIL); an online policy costs +12-38% in model units.
The serious architectural alternative to store-then-optimize; needs PUT-path latency and crash semantics. L.

## Needs larger resources (with scaled-down alternatives)
- Real cloud, real media, power loss, equal-contract competitor baseline (F14 queue; D16; F13-001..004): owner may
  spend money. Scaled-down: signed local S3 server with WAN emulation (tc netem) and dm-flakey fault injection.
- OT-1 unified object table and remote-first store (F16-I001/I008, [L2]/[L3]): new format. Scaled-down: F16-I011's
  engine-compatible binary journal record on small-object workloads.
- Optimizer at >1 GB logical: heap and CPU scaling of [N2]/[D5]/[D6]. Scaled-down: dev-size stores with a 4x
  replicated npm collection, heap profile per 100 MB.
- Context-model coder (F15-I010, [L4]): decode CPU budget unknown. Scaled-down: per-pack coder choice by trial.

## Severe findings at 48f26a3
| finding | state | evidence |
|---|---|---|
| F14-001 CRITICAL (remote collect with a lost stub) | ALREADY_FIXED: collect refuses, nothing deleted (one and all stubs) | raw/recheck-severe-48f26a3.log |
| F8-001 CRITICAL (collect fails open) | ALREADY_FIXED: collect refuses and deletes nothing (eacces, nosidecar, magic) | raw/recheck-f8-001-48f26a3.log |
| F8-002 HIGH (store-copy identity) | still reproduces: 2 of 6 acknowledged objects lost after restore (F18-006) | raw/recheck-severe-48f26a3.log |

## Owner-facing program
1. **Near-term, native implementation candidates** (each with a patch or a one-line policy change, no format
   change): [N2] adaptive soft limit (patch on 48f26a3, H-1/H-2); [N9] forced root offered to discovery (research flag in the gate patch; frozen H2 PASS); [N4] F15's COVER cold dictionary and [N5] LZRC
   window pool (patches in F15, not evaluated by DF29-DF31); [N3] a locality rule only once a mixed rule passes the 0.5% bytes gate. Owner decision first: [N1] F8-002.
2. **Deeper research campaigns:** optimizer quality and cost as one program ([N6] search starts, [D4] estimator, [D5]
   parallelism, [D6] heap, [D11] dependency lifetime); cold coding ([D2] multi-dictionary, [D12] large dictionaries,
   [D8] root coding); metadata ([D1] journal segments, [D3] per-object metadata, [N7] open cost).
3. **Long-horizon alternatives with clear unknowns:** [L1] write-time reverse deltas (PUT latency, crash semantics),
   [L2] OT-1 (migration of every store), [L3] remote-first layout (contract for online compaction).

## Still unexplored with high potential after F18
- Whether the optimizer's bytes can be had at ingest time at all ([L1]): no engine prototype exists.
- How much of the version-family gap to a zstd chain is the root's coder ([D8]): partly answered by controls (the root's gap is mostly coding each chunk alone; [D8]); open is what a chained root record costs on random reads.
- A planner objective whose model equals the engine's realized bytes and read costs on families (F17-009 showed it
  for cold packs; F18-005 shows the pairwise model is not it).
- Optimizer behavior above 1 GB logical (heap, CPU, plan cache) on this host class.

## Do not repeat without a new premise
Estimate-gated candidates as is (F18-003), the pairwise chain model as objective (F18-005), out-of-sample collection
libraries (F15-003), in-place anchor libraries (F15-010), key-ordered value blocks (F16-006), SQLite substrate
(F16-009), unit-local bases (F17-007), k-means assignment (F17-002).
