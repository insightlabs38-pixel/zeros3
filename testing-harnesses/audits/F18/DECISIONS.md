# F18 decisions and production gap

Source `48f26a3`. "Dev", "holdout" and "H2" as in HOLDOUT.md; holdout rules H-1..H-8 were frozen at 03:57Z and
pushed (3fad3c6) before the holdout was fetched; the second holdout's rules R2-1..R2-5 at 04:20Z (96bc465), before
H2 was fetched, for the two mechanisms built after the first holdout. CPU is optimize CPU-s of the child process; bytes are the store's final
authoritative allocation after the full maintenance chain. Dispositions are research recommendations; nothing here
assigns implementation authority.

## Decision table

| mechanism | actual benefit (measured) | complete costs | conditions | evidence level | alternatives | disposition |
|---|---|---|---|---|---|---|
| **Soft limit follows the live heap** (F18-001, F18-I001; `patches/F18-001_adaptive_soft_limit.patch`) | Optimize CPU dev 374 -> 67.5 CPU-s, holdout 343.6 -> 63.1 (no limit 59.4); wall 129 -> 52 s, 116 -> 48 s; identical plans and bytes | Peak RSS 704 MiB vs 588 at the CLI default (holdout), below the no-limit 733; the 192 MiB flag stops being a heap target | CLI maintenance with an optimizer heap above the flag | Dev + frozen holdout H-1/H-2 PASS | `GOMEMLIMIT=off` (same CPU, +4% RSS); a larger default flag; a smaller heap (F18-I002) | **INTEGRATE_CANDIDATE** |
| **One trial locality (32)** (F18-002, F18-I003) | CPU 0.61-0.64x dev, 0.60x holdout | Bytes +1 block on dev, +0.53% on holdout (H-3 rule <= +0.5%: FAIL); per pair up to 23% of the best trial bytes (bcd-json) | Offline optimize | Dev + holdout | Estimate-chosen locality; mixed rule | **HOLD** as a default change; **DEEPEN** the mixed rule |
| **Estimate-chosen locality per base** (F18-I006, gate `loc`) | CPU 0.71x dev, 0.80x holdout | Bytes -0.09% dev, +0.49% holdout (H-3 PASS, narrowly) | Offline optimize | Dev + holdout | Encoder-aware estimate (F18-I005) | **DEEPEN** (together with F18-I005) |
| **One cheap base per object** (F18-003: `-candidates 1`, estimate gate K=1, 2) | CPU 0.40-0.58x | Keeps 63-81% of the reduction on dev, 81-82% on holdout (H-4: < 90%, holds) | Offline optimize | Dev + holdout | Encoder-aware estimate | **REJECT** as is |
| **Encoder-aware program estimate** (F18-I005) | Not built. Today's estimate loses 4.2% of the best trial bytes per target (ts-js 14.8%) | One entropy pass over the transformed program per option | Any | Cause measured (pricing matrix) | Cheaper trial coder for ranking (F18-I012) | **DEEPEN** |
| **Root-aware discovery: the key's forced root as one more candidate** (F18-010, F18-I017; gate `ADDROOT`) | Holdout: the frozen `union` lane (4 nearest newer versions added) -1.58% whole store, bcd-json -29.2%, vue-js -7.8%; ADDROOT alone reproduces it exactly (37,072,896 B, same plans) with one added candidate per version; H2: R2-3 PASS (three-js -3.81%), no family worse (R2-1); dev unchanged | Optimize CPU 1.08x on the whole holdout store (64.2 vs 59.4 CPU-s; union 68.7), 1.04-1.11x on H2, up to 1.21x on a family where it changes the plan (bcd-json); peak RSS +2%; history reads not slower (bcd-json 0.28 vs 0.35 s) | Keys with retained history; default `-order newest` | Frozen holdout lane + post-holdout lanes + H2 | ADDNEXT=4 (same gain, more encodes); a discovery that ranks bases by their chance of staying a root | **INTEGRATE_CANDIDATE** (default-on, after a unit test; today a research flag) |
| **Extra search start: depth-level enumeration** (F18-004, F18-I008; gate `LEVELSTART`) | Dev esb-elf: objective -4.0%, bytes -3.9% (better than the plan the frozen H-7 rule looked for); no change on ts-js, mime-json and the four holdout families (holdout H-7 FAIL: 0 of 4); H2: R2-2 FAIL (rollup-node -0.21% only); whole dev store -0.83%; 0 of 34 holdout partitions | Search +0.4-0.5 s per store; optimize CPU within noise (H2 both/default 1.04x); none worse | Partitions of 2..8 nodes | Dev + post-holdout + H2 | Per-partition oracle (heavy tail: > 10.5 min on ts-js); F17's pin-free start | **HOLD** as a default; **DEEPEN** search quality (which partitions it misses) |
| **Newest-anchored same-key discovery only** (F18-I007, hook `nextN`) | Dev 99.4% of the default's reduction at 0.58x CPU; holdout whole store -0.22% at 0.57x (H-5 PASS vs forward chains) | Loses other bases: rdom-js +31% on holdout | Versioned keys | Dev + holdout | Default discovery plus the forced root | **HOLD** as a replacement for discovery; evidence for F18-I010 |
| **Same-key candidates added to discovery** (gate `ADDNEXT=4`) | No change on dev; holdout -1.58% (H-8 PASS) | +16% optimize CPU vs no limit (68.7 vs 59.4 CPU-s) | Versioned keys | Dev + holdout | ADDROOT (the same plans on vue-js with one candidate) | **REJECT** in favour of ADDROOT |
| **Exact pairwise chain model as planner objective** (F18-005, F18-I009) | Model optimum is 1.85x worse in the engine (ts-js 5.55 vs 3.00 MB) | - | - | Dev (engine through the plan hook) | Model built on the engine's option prices | **REJECT** |
| **Plan replay** (F18-I011) | Same bytes at 0.31x CPU (dev) | Needs an earlier plan | Later passes | Dev | Plan cache (DF24/DF28) | **HOLD** |
| **Write-time reverse deltas** (F18-I010) | Not built in the engine. Model: +12-38% over the exact optimum online | PUT-path encode, re-encode on depth overflow, crash semantics | Versioned keys | Model + offline hook evidence | Store-then-optimize (today) | **DEEPEN** (research prototype) |
| **Chained root record** (F18-I016, D8; not built) | Control only: predecessor-primed blocks recover 33-53% of the per-chunk loss (roots are 1.41x whole-file zstd, 1.13x per-block zstd) | Decoding a chunk needs its predecessor's tail (random reads touch two chunks); new record mode | Large objects coded as many CDC chunks; roots of version families | Controls (zstd), engine root stores | Larger CDC chunks for cold roots; per-pack LZRC dictionary (exists, 32 KiB) | **DEEPEN** |
| **Optimizer heap reduction** (F18-I002) | Not built; three holders 143/138/165 MiB of a 520 MiB peak | Engineering in candidate generation | Heap budget enforced | Heap profile (dev) | Adaptive limit (F18-001) | **HOLD** unless `-max-memory-mib` is a hard budget |

## Serious alternatives considered
1. **Store-then-optimize vs write-time newest-anchored deltas.** Offline, newest-anchored same-key bases alone keep
   the default's bytes on the whole dev and holdout stores (99.4%; -0.22%) but lose 31% on one holdout family whose
   best bases are not the nearest newer versions, and the chain model's newest-root optimum is up to 8.6% above
   unconstrained (H-6 FAIL). The engine's default `-order newest` already keeps each key's
   newest version in CDC, so the write-time variant would gain by doing the work per PUT instead of in a whole-store
   pass, not by faster latest reads. Unknown: PUT latency, written bytes, crash semantics. A research prototype, not
   a recommendation.
2. **Exact layout oracle vs the engine's search.** The pairwise model is not the engine's objective (F18-005); the
   engine's own per-partition oracle has a heavy tail (> 10.5 min on a 6-version family). The level-start search
   (F18-I008) is the bounded middle: at most 4,096 evaluations of the engine's own objective per partition, and it
   found a plan better than any the engine or the hooks had produced on esb-elf.
3. **Estimate-first planning vs trial encodes.** Refuted as is (F18-003): the estimate misranks because it prices
   the matcher's program, not the encoder's output.
4. **External delta tools.** zstd `--patch-from` chains are 1.2-1.6x (dev) and 1.3-3.2x (holdout) smaller than the
   engine's version-family stores; the anchor is 42-74% of a chain, so the root's coding is the first suspect
   (F18-I016). Measured afterwards with controls (raw/rootsplit.jsonl): each family's newest version alone in an engine store costs 1.41x whole-file `zstd -19` summed over seven families, but 1.13x zstd -19 on the same file cut into independent 64 KiB blocks (0.98-1.04x gzip -9 per block). Most of the root's cost is therefore coding each CDC chunk on its own, the price of chunk-level dedup and random access, not a weak coder; priming each block with its predecessor's last 32 KiB recovers 33-53% of the block-to-whole gap in zstd. The root is 26-66% of each family's gap to the best chain; the rest is in the deltas.

## Gap to production readiness
- **F18-001 patch:** 18 added lines in `main`'s runtime setup; tested only through the CLI optimize path on two stores of
  155-192 MB on one 4 vCPU host; no unit test, no `-race` run, no measurement of `migrate`/`repack`/`verify`, no
  memory-pressure test (a host with less RAM than the live heap now pages instead of collecting). Needs review of
  what `-max-memory-mib` promises operators.
- **Locality and estimate gates:** research flags only (`zeros3-gate`), off by default; the holdout shows the bytes
  cost is corpus dependent, so neither is a default change.
- **ADDROOT:** a research flag (`zeros3-gate`), off by default, no unit test. Confirmed on the second holdout (five
  families, per-family stores) and, after the fact, on the first holdout's whole store; 3 of 12 version families gain, so
  most stores pay 4-11% more optimize CPU for nothing. Untested: stores where the newest version is not kept as CDC
  (`-order` other than newest), keys with long histories.
- **Level start:** a research flag, no unit test; budget (4,096 selections, MaxEvals/8) is a first guess and
  partitions above 8 nodes are untouched; not confirmed on H2 (R2-2 FAIL).
- **Write-time deltas:** no engine code; only model and offline evidence.
- Not run: stores above 192 MB logical, other hosts, real cloud or media, concurrent PUT load during optimize.
