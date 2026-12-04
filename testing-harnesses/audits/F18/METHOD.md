# F18 method

All engine measurements run the real engine at **48f26a3** (DF31 close; `zeros3.go` sha256 `ee47a34d...`), built
with Go 1.27.0 in detached worktrees. Binaries:

| binary | source | purpose |
|---|---|---|
| `zeros3-base` | pristine 48f26a3 | every reference lane |
| `zeros3-prof` | 48f26a3 + `code/zeros3_f18prof.go` + one `defer` in `main` | CPU profile of a CLI run (tooling) |
| `zeros3-hook` | `zeros3-prof` + `code/zeros3_f18hook.go` + one line in the optimize case | research discovery hooks, peak heap profile (`patches/F18-research-hooks.patch`) |
| `zeros3-adapt` | 48f26a3 + `patches/F18-001_adaptive_soft_limit.patch` | candidate patch (adaptive soft limit) |
| `zeros3-gate` | 48f26a3 + `patches/F18-research-gate.patch` (the hooks patch, `code/zeros3_f18gate.go`, two edits in `memOpts`, two lines in discovery, one in `searchGroups`, two report lines) | research flags, all off by default: estimate gates (`ZEROS3_F18_GATE`), same-key candidates added to discovery (`ZEROS3_F18_ADDNEXT=N`), the key's forced root added (`ZEROS3_F18_ADDROOT`), one more search start (`ZEROS3_F18_LEVELSTART`) |
| `f18.test` | the `zeros3-gate` source + `code/zeros3_f18_*_test.go` (tag `f18`); hooks and gates off unless set | ingest, read-back, pricing harnesses |

## Workloads
`code/fetch_f18.py` fetches public npm registry tarballs (sha512 integrity checked) and writes one file per object
plus `manifest-<split>.tsv` (family, kind, name, size, SHA-256). Dev (154,827,073 B, 2,502 objects): version
families ts-js (typescript.js x6), esb-elf (esbuild ELF x6), mime-json (mime-db db.json x8); npmA (14 packages,
every file); tgz (4 tarballs); rnd/small controls. Holdout: frozen in HOLDOUT.md before any holdout byte was read.
Versions of one file go to one key in version order, so the store holds them as native retained history (no
pruning in any lane).

## Lane (`code/engine_lane.py`)
Ingest once in-process (`TestF18Ingest`, the PutObject path the HTTP handlers use), then for each configuration
copy the store and run the offline maintenance an operator runs: `authority optimize -apply [flags]`, `gc -apply`,
`repack -apply -recompress -max-live-percent 100`, `compact`, `gc -apply`, `verify -deep`; optionally
`TestF18Read` reads every object back (current versions through the served GET path, history through verified
manifests) and compares bytes and SHA-256 with the corpus file. Receipts per step: wall, CPU of the child
(`getrusage(RUSAGE_CHILDREN)`), peak RSS, allocation (`st_blocks*512`) with and without the disposable
`plan-cache/` and `remote-cache/` directories, the optimizer's report. Lanes run strictly one at a time on a 4 vCPU
shared VM; a lane that overlapped other CPU work is marked and rerun.

**Rules fixed before measuring.** A configuration that changes only the Go runtime policy must reproduce the
reference plan (same changes and planned bytes) and the same final allocation; CPU is compared only then.
Configurations that change the plan are compared on final authoritative allocation, optimize CPU, read-back time
and exactness together. One sample per lane unless stated; differences under ~5% CPU are not claimed.

## Track A: where the optimizer's CPU goes and what the bytes need
1. CPU profile (pprof) of the CLI optimize at defaults; decomposition by engine function.
2. Go runtime policy matrix: GOGC 25/100/off x soft limit 192/384/512/640 MiB/off (env `GOGC`, `GOMEMLIMIT`,
   which the CLI honours); `GODEBUG=gctrace=1` for live-heap sizes; peak heap profile (`ZEROS3_F18_HEAPPROFILE`).
3. Candidate patch: the soft limit follows the live heap (never below `-max-memory-mib`).
4. Knob ablation of the planner (no soft limit): `-candidates 1`, `-locality 32`, both, `-discovery sketch`,
   `-retain-delta-plans`, plan cache off.
5. Plan replay (`ZEROS3_F18_HOOK=plan`): discovery returns exactly the bases the default optimize chose, so the
   remaining CPU is encoding, pricing and apply without search.
6. Pricing experiment (`TestF18Price`): for every ordered version pair and locality, the engine matcher, then the
   sampled program estimate vs the full trial encode; every trial blob decoded by an independent applier.
   `code/price_analyze.py`: calibration, per-target choice of (base, locality) by estimate vs by trial bytes.
7. Estimate gates (`zeros3-gate`, `ZEROS3_F18_GATE`): `est<K>` keeps the K single-base candidates with the smallest
   locality-0 program estimate before any trial encode (multi-base sets unchanged); `loc` encodes, per base, only the
   locality with the smallest estimate. Discovery, verification, search and apply stay the engine's.

Read-back (`TestF18Read`) since 03:27Z: `F18_READ_REPEAT=3` reads every object three times (each must return the
same bytes) and reports the per-object median wall and CPU summed per family (`wall_med_s`, `cpu_med_s`) beside the
first, checked read.

## Track B: orientation of version chains
`ZEROS3_F18_HOOK=prev1|next1|prevN|nextN`: discovery offers only same-key versions, the nearest earlier (forward,
oldest-anchored) or nearest later (reverse, newest-anchored) one(s); the optimizer's normal pricing, search and
apply decide. Compared on bytes, current-version read time, history read time and exactness.

Exact chain model (`code/chain_model.py`, small instances): per version family, edge cost = smallest trial bytes of
(target, base) over the measured localities, root cost = zlib-6 of the version. Exact optimum over depth-<=D layouts by
enumerating level assignments (3^n, 4^n), the same with the newest version forced to be a root, fixed shapes (star,
depth-capped chains), an online write-time reverse policy, and the engine's default plan priced in the same units.
Model bytes are not store bytes (no shared CDC chunks, no read pricing, no LZRC recode): its optimum is tested in the
engine by offering it through the plan hook on per-family stores (`code/run_dev_batch4.sh`).

## External controls
`code/controls.py`: zstd 1.5.5 `--patch-from` (level 19, `--long=27`) and xdelta3 3.0.11 (`-9`) chains in both
orientations per version key, anchors zstd-compressed, every member decoded and SHA-256 checked.
`code/restic_lane.sh`: restic 0.17.3 (DF28's pinned release, sha256 `5097faed...`) backs up the same split.

## Holdout
Selection and acceptance rules H-1..H-8 were frozen in `HOLDOUT.md` and pushed (3fad3c6) before any holdout byte was
fetched; `code/run_holdout.sh` runs exactly those lanes and `code/holdout_eval.py` applies the rules to the receipts
(final bytes from the verify step, plans from the optimize reports). A failed rule is reported as failed; no rule was
changed after the fetch.

## Post-holdout exploration (not ruled on)
Two mechanisms suggested by the holdout were built afterwards and are labelled exploratory (`code/run_explore.sh`,
`raw/explore*.jsonl`), on per-family stores of both splits and on both whole stores, one binary (`zeros3-gate`) for
every lane:
- **Forced-root candidate** (`ZEROS3_F18_ADDROOT`): after region discovery, offer each version of a key with history
  that key's newest version, which `-order newest` keeps in CDC (so it never adds depth).
- **Level start** (`ZEROS3_F18_LEVELSTART`): for each partition of 2..8 nodes, enumerate the assignments of depth
  levels 0..MaxDepth; give each node its cheapest allowed option (static price: record allocation plus own component
  bytes) whose bases all sit on lower levels; evaluate each distinct selection (at most 4,096) with the engine's own
  objective and feasibility; run the engine's local search from the best with an eighth of `MaxEvals`; keep the result
  only if feasible and better by more than 1. Stats per run on stderr (`F18_LEVEL`).

## Second holdout (H2)
Because the forced-root candidate and level start were designed after holdout 1 was seen, holdout 1 cannot confirm
them. A second split of five version families (no key, package or file overlapping dev or holdout 1) and rules
R2-1..R2-5 were frozen in `HOLDOUT.md` and pushed (96bc465) before it was fetched. `code/run_holdout2.sh` ingests each
family into its own store and runs the frozen lanes (cdc, default, addroot, lstart, both) with `zeros3-gate`,
`GOMEMLIMIT=off` and three timed read-backs; `code/holdout2_eval.py` applies the rules. H2 has per-family stores only.

## Root and delta bytes (`code/run_rootsplit.sh`)
To split the gap to a zstd `--patch-from` chain (F18-009) into the root's coding and the deltas, the newest version of
each version family (dev and holdout 1) is ingested alone into its own store with the pristine binary and run
through the CDC maintenance chain (a separate store with one 1-byte object measures the fixed per-store cost); its final allocation is
compared with `zstd -19 --long=27` and `gzip -9` of the same file. Each store also holds metadata and 4 KiB allocation
units, so small families carry a fixed overhead.
