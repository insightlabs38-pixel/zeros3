# F18 method

All engine measurements run the real engine at **48f26a3** (DF31 close; `zeros3.go` sha256 `ee47a34d...`), built
with Go 1.27.0 in detached worktrees. Binaries:

| binary | source | purpose |
|---|---|---|
| `zeros3-base` | pristine 48f26a3 | every reference lane |
| `zeros3-prof` | 48f26a3 + `code/zeros3_f18prof.go` + one `defer` in `main` | CPU profile of a CLI run (tooling) |
| `zeros3-hook` | `zeros3-prof` + `code/zeros3_f18hook.go` + one line in the optimize case | research discovery hooks, peak heap profile (`patches/F18-research-hooks.patch`) |
| `zeros3-adapt` | 48f26a3 + `patches/F18-001_adaptive_soft_limit.patch` | candidate patch (adaptive soft limit) |
| `f18.test` | 48f26a3 + `code/zeros3_f18_*_test.go` (tag `f18`) | ingest, read-back, pricing harnesses |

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

## Track B: orientation of version chains
`ZEROS3_F18_HOOK=prev1|next1|prevN|nextN`: discovery offers only same-key versions, the nearest earlier (forward,
oldest-anchored) or nearest later (reverse, newest-anchored) one(s); the optimizer's normal pricing, search and
apply decide. Compared on bytes, current-version read time, history read time and exactness.

## External controls
`code/controls.py`: zstd 1.5.5 `--patch-from` (level 19, `--long=27`) and xdelta3 3.0.11 (`-9`) chains in both
orientations per version key, anchors zstd-compressed, every member decoded and SHA-256 checked.
`code/restic_lane.sh`: restic 0.17.3 (DF28's pinned release, sha256 `5097faed...`) backs up the same split.
