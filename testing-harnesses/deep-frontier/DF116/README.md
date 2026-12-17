# DF116: representation construction, admission and online realization

Even contributor (DF115 integrates). Baseline research/next 19eb389c (DF114_COMPLETE). Host 4 vCPU, 15 GiB, Go 1.27.0.
Lab: `code/` (tag df116lab; `mkbin.sh`, `build.sh FAM POLICY STAGES ARM`: PUT, optimize `o`, 4 online maintenance
passes `g`, exact read-back of every version, verify -deep). Corpora (`raw/`): dev d-pythia (pythia-14m fp16 steps
140k-143k, one key) and d-pythiax (same files, one key per step); held-out, named before fetching: h-p31 (pythia-31m
steps 141k-143k) and h-p70 (pythia-70m-deduped fp32 steps 142k/143k), each per-key and cross-key (`x`); controls c-mix
(authentic Go toolchain binaries, LLVM/clang/mesa shared libraries, Go source tars) and c-rand (2 x 20 MB random).

## A. Cost map at the pin (raw/queue1.log, raw/builds)
* Hot profile: every ZN7 container of a checkpoint history was dry-encoded and none could be admitted (read budgets):
  d-pythia 15-17.6 s CPU and 2.95 GB read for no change; h-p31 25.4 s, h-p70 50.8 s.
* Cross-key checkpoints (one key per step) got no ZN7 option: region discovery nominates no base between trained
  weights and the container's bases came from the target's own key only (d-pythiax 113.6 MB vs 87.6 per-key).
* Realized vs planned bytes (allocated after maintenance): h-p70 hot planned 298.0 MB, realized 332.4; h-p70x default
  planned 269.0, realized 337.3 (CDC-only price 327.1, so the selected fp32 model reps were a net loss). Cause
  (`TestDF116Dissect`): the representation's 67 MB raw pack was declined by maintenance's raw screen forever.
* d-pythia realized 87.6 vs planned 76.9: 7.3 MB are shard directories of 1,551 loose 32 KiB ZN7 pieces (DF101 never
  packs block-filling files), 2.2 MB the newest version's CDC pack (7.8% saving, below the 25% rewrite bar).
* c-mix: 33 XD trial encodes (54 s) for a 2.9 MB planned saving; 12.0 MB of authority pieces stayed loose and raw.
  Its 10.5 MB plan cache buys the replan: second pass 7.9 s CPU with it, 123 s without (raw/queue4.log); kept.

## B/C. Changes (candidate: see STATE)
1. **ZN7 read-budget screen** (`zn7Settle`, `zn7MayMeetBudget`). Under a read budget, containers wait until every
   option exists and are encoded only if a skeleton (body record, ZN7 replay, COPY of the first base, no own pieces)
   can meet the budgets against some depth-feasible option of the base; exact, not an estimate (a base with bases of
   its own is not bounded: encoded). Differential oracle `TestDF116ZN7BudgetScreenExact`: 22 budget/layout cases
   plan identically with and without the screen. Interleaved A/B d-pythia hot: 16.8-17.6 -> 9.4-10.3 s CPU, reads
   2.95 -> 0.32 GB, same plan; held-out h-p31 hot 25.4 -> 18.0 s, h-p70 hot 50.8 -> 41.7 s, same plans.
2. **Layout-family nomination** (`zn7FamilyNear`): live model nodes of a bucket with the same tensor names form a
   family; a target is offered its nearest members in creation time (two each side, no all-pairs) and, under the
   newest order, the family's newest as root; the newest member gets no family bases (it stays at its own record,
   like a key's newest version). d-pythiax 113.6 -> 87.3 MB (= per-key); h-p31x 184.0 -> 165.5; h-p70x 337.3 -> 216.5.
3. **Containers encoded before their bases change form** (`zn7Ahead`): with (2), h-p70x's base became a model rep
   first in apply and every tensor read reconstructed the whole member (apply 200 s, 90 GB read). Now 70 s CPU total.
4. **Raw screen samples large records by 32 KiB slices** (`rawSampler.savingOf`): a pack of 64 KiB-1 MiB records spent
   its 128 KiB budget on one record. Rep packs: true saving 0.505, old estimate 0.23-0.24 (declined), new 0.29-0.43;
   18 other raw packs (c-mix, d-pythia, h-p31): decisions agree with the true saving 18/18 (old 18/18), reading
   131 KiB instead of 145-371 KiB (`TestDF116RawSample`). h-p70 hot realized 332.4 -> 298.5 (planned 298.0); h-p70x
   hot 337.3 -> 269.4 (planned 269.0).
5. **Loose files priced with their compression** (`looseSaving`): DF101 priced a packed loose file raw, so only
   filesystem slack could pay. A pass samples 256 KiB of candidates. c-mix (2 h of quiet simulated by the lab):
   150.8 -> 145.4 MB, 206 of 315 files packed; incompressible files of the same sizes stay loose.
6. **Large records stage their pieces in packs** (`authPieceSink`, writeBlob, zn7Encode): as an ingest of that size
   would (packSink keeps a small remainder loose; small records stay loose CAS). Same-binary-family A/B, lab quiet
   time equal (raw/queue6-7): d-pythia 87.6 -> 80.4 MB (planned 76.9), optimize write_bytes 61 -> 52 MB; h-p31x
   165.5 -> 159.9; h-p70x 216.5 -> 207.7 (planned 206.1); c-mix 145.4 -> 144.6.

Totals, baseline -> candidate (allocated after maintenance; every version read back exactly, verify -deep clean):
d-pythiax 113.6 -> 80.4 MB; h-p31x 184.0 -> 159.9; h-p70x 337.3 -> 207.7 (optimize CPU 46 -> 78 s); h-p70 hot 332.4 -> 298.5; c-mix 150.8 -> 144.6; c-rand, d-posts, d-papers unchanged;
d-blogs (Parquet) 5.85 -> 5.72. Read cost the mixed profile accepts for a cross-key family (d-pythiax, p50 over
all four steps, raw/reads-pythiax.txt): warm 4 KiB 0.18 -> 2.6 ms, 1 MiB 2.6 -> 15.9 ms, whole 17 -> 160 ms; cold
whole 199 -> 438 ms, as DF110 measured for one key; the hot profile screens these containers out.

Not changed, with evidence: the plan cache budget (above). Residual planned-vs-realized gap of fp16 CDC packs:
the planner prices current chunks compressed (packPriceLen, 6-8% on fp16) while maintenance rewrites a raw pack only
for 25% (archiveMinBenefit): h-p31x realized 159.9 vs planned 149.5, d-pythia 2.2 MB; it understates what options
save against CDC (never overstates it), and changing CDC prices moves every plan, so it is reported, not changed.
XD trial admission on executables (c-mix: 33 trials, 54 s, 2 selected): under the mixed profile a delta's read
penalty is ~0.2 MB-equivalent against MB savings, so no sound pre-encode bound exists; the ZN7 screen is the sound
case (budgets). Duplicate dry+apply ZN7 encodes (d-pythia 3.8 s dry, 2.7 s apply) remain: reuse would stage every
rejected container's bytes (33 MB of 84 MB written for nothing on d-pythia).

Tests (`zeros3_df116_test.go`): TestDF116ZN7BudgetScreenExact (differential oracle), TestDF116ZN7Family (cross-key
containers, newest kept, exact reads through reclaim/reopen, idempotent second pass, ahead encode, transfer refused
without zn7 and exact on a peer, base deletion and replan), TestDF116RawSampleSlices, TestDF116LooseCompressionPays.
Focused lanes (raw/focused2.txt: DF24/28/32/41/45/53/72/84/85/101/105/109-111/114/116, F39, AuthorityZN7) pass;
targeted race on the family, ZN7 and loose tests (packSink now stages authority pieces).

Limit: scheduled slices are scoped by key directory, so a one-directory-per-step series forms family containers in
whole-store passes only (IDEAS).

## Interfaces for DF115 / integration
No persistent format change; no plan-cache kind or key change. `rgReplayCost[rgReplayZN7]` (DF115 may refit it)
drives the screen directly. New report fields: `zn7.screened`, `zn7.family`; `prepared_encodes` counts ahead-encoded
containers. Test seams: `rgZN7NoScreen`, `rgZN7NoFamily`, `rawSampleWhole`, `maintLooseSampleOn`. Generated: Source map
(DF106 `code/tocshift.py`) and `rgProducerSource` regenerated (producer sums unchanged); regenerate after merging.
