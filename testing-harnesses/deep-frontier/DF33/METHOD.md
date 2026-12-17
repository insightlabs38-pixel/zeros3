# DF33 method

## Question
How much of the restart loss of cold (LZRC, 64 KiB restartable blocks) packs can a pack-local context recover while
every block stays independently authenticated and readable, and at what maintenance, read, remote and memory cost?

## Production path measured
`zeros3_df33_panel_test.go` (tag `df33bench`), per family: the engine's own write path builds a CDC store once (hot
tier, then gc/repack/compact as `econReclaim`), a copy gets `tier init cold`, policy `current` and `history` -> cold,
then `tier rebalance -apply` (64 MiB packs, compression auto) - the path compact/repack/rebalance/online placement
share (`stageNativeDict` has one call site). Recorded per lane: cold pack bytes with the codec decomposition (codec-7
dictionary records, codec-6 LZRC records, other), store allocation without the plan cache, rebalance CPU (process
rusage) and wall, peak RSS, then with a cold dictionary cache: every current and retained version read whole and
compared with its manifest SHA-256 (read CPU/wall), 400 random 4 KiB ranges (local latency), and `verify -deep`.
Remote lane (`DF33_REMOTE=1`): `remote init` against the engine's own S3 handler behind the DF22 shaper (20 ms RTT,
200 Mbit/s each way; emulation, not WAN), `remote offload -apply`, then retained local bytes (stubs + read indexes),
remote object bytes, 200 isolated 4 KiB reads and every whole version with a fresh page cache and cold dictionary
cache: GETs, response bytes, wall. Incumbent = the same harness compiled against `195bb29` (DF32 close).

## Inputs
Dev = the F15 panel, rebuilt from the pinned public registries with their published digests (`code/fetch_f15.py`,
`raw/dev-manifest.tsv.gz`): 13 families (versioned JS and ELF, npm collections, JSON collections, Python extension
modules, a model file, random and gzip controls) plus `mixD` (jsonA + npmA + binA in one store, 3,076 objects).
F15's former holdout families are dev here: F15 and F17 have already inspected them.
Holdout = new families no audit used (`code/fetch_holdout.py`, frozen in `FROZEN.md` before the fetch).

## Designs compared (Phase B)
1. Incumbent: DF23's sampled 32 KiB dictionary, always staged.
2. `cover`: F15's COVER selection at 32 KiB, admitted against no dictionary.
3. `inc`: DF23's dictionary and COVER 32 KiB as candidates, best net wins.
4. `big` (adopted): `inc` plus COVER suffixes of 64 KiB, 128 KiB and 256 KiB - 4 (one selection; strongest segments
   last), never over 1/16 of the batch. Net = (probe saving per block) x (batch blocks) - 2 x (stored stream).
5. Several dictionaries per pack (B3), instrument only (`zeros3_df33_oracle_test.go`, tag `df33oracle`): units are
   the 64 KiB blocks of a family; D1 = design 4; D2 = COVER over the half of the units D1 helps least; every unit coded
   exactly with none/D1/D2; per-unit oracle and an 8-mer affinity rule, each charged two copies per dictionary.
Cross-record (predecessor) context was not built (LEDGER H4, IDEAS).

## Bounded work per cold pack (selector)
Sample: up to 1,024 records spread over the batch, middle 64 KiB each, 4 MiB (32 KiB) or up to 32 MiB (larger sizes,
64 x size). Probe: the first block of up to 32 records halfway between spread ones, at most max(256 KiB, batch/8)
and 2 MiB. Candidates: none, DF23, up to four COVER sizes; trial coded concurrently on min(maintWorkers, 4)
goroutines, COVER overlapped with the baseline trials. Deterministic: depends only on the batch.

## Charging
Both dictionary copies count (they are in the pack); stubs count the cited dictionary once more locally (the read
index); remote bytes are the offloaded objects. Timing: one 4-vCPU host, single process per lane, no concurrent
heavy jobs during timed lanes (the second screening rep in `raw/dev-remote-screen.jsonl` overlapped a test run and
is screening only). Page cache not dropped.
