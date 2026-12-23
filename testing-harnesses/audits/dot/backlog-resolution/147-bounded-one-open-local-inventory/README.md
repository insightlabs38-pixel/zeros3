# 147: Bounded one-open small-local pack inventory

D62-H, follow-up to 145. Accepted independent native patch against exact DF139 `8c8941471b643db3f833a6246fb3f0795041c396`, engine `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`. Automatic selection only for inventories of >=512 hot packs where 32 evenly sampled file sizes are <=16KiB. The sample is a performance choice, never an integrity decision. A speculative pass gets exact row count from the existing validated scanner, with an atomic reservation before per-pack allocation capped at 128K extra locator rows (~6.7 MB). If the real count exceeds this internal allocation budget, return to the existing full-size hint+load path; no storage capability limit. Existing mixed-tier and large ordinary inventories keep their old algorithm. No payload prefetch by default.

Shared native pack-index worker's layout validation, repeat detection, filename identity, and dictionary-row exclusion are unchanged. Process rows in exact inventory/pack order, repair numbering across skipped packs, then use ordinary native global index construction and duplicate/clash semantics. No locator or pack format change. Actual source-independent ELF-derived 64-byte rows, controlled 8,000 one-row packs and 1,000×128 dense packs with ordinary cross-pack duplicate records. Compare every known exact lookup, pack metadata, and clash record with original native path. Also compare ordinary unavailable file attribution, exact low-budget fallback, and mixed-tier admission refusal. No trust reused or skipped.

Six rotating paired warm-cache repetitions, actual tmpfs and native cloud ext4:

| Workload | Legacy opens → adaptive | Median wall ms legacy → adaptive | Total allocated B legacy → adaptive |
|---|---:|---:|---:|
| tmpfs 8k tiny | 16,000→8,000 | 36.42→25.54 | 9,748,120→8,734,648 |
| ext4 8k tiny | 16,000→8,000 | 35.86→20.17 | 10,515,640→9,119,704 |
| tmpfs 128k dense | 2,000→2,000 | 16.83→15.84 | 8,611,600→8,611,936 |
| ext4 128k dense | 2,000→2,000 | 16.51→15.54 | 8,707,600→8,707,984 |

Tiny allocation -10.4/-13.3% and actual open reduction 50%; median ext4 wall -43.7%, tmpfs -29.9%. Dense essentially retains original work and allocation, with 32 inexpensive sample stats only until first large sample (not a performance claim). This is physical native generated inventory and warmed filesystem cache, not fleet/cold-media or full store open speed. Current derived locator run and incremental uncovered-inventory paths remain unchanged. Additional speculative row memory bounded, no external rejection at cap. No cumulative integration.

Reproduce with Go 1.27, exact owner plus independent native patch; copy both test files and set ZEROS3_LZRC131_ROOT to input root in source.sha256; `go test zeros3.go zeros3_backlog_inventory145_test.go zeros3_backlog_inventory147_test.go -run '^TestBacklogInventory147$' -v`. TMPDIR on ext4 for filesystem panel, allow temporary storage and same filesystem as staging. Exact owner producer identity regenerated (source map and identities included). Ordinary, ext4, strict retire, race and identity all pass; exact patch replay matches tested blob 9d47e7a27ec66febf5e646d825cbc778caa2cf3b. Full campaign gate not run.
