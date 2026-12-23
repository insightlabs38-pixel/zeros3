# 164: Direct per-group native dictionary assignment without a full pricing matrix

F17-I001/I002/I011, follow-up to 161's actual context-opening matrix. Exact DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Instead of pricing every record under every candidate, deterministic histogram groups, COVER context per nontrivial group and two spread 16KiB samples per group/candidate. Weighted group probe cost and two physical dictionary copies determine best bounded context subset. Assign each group one context and encode every full record once. Compare actual native stagePack baseline to this direct test-only native pack writer, with or without training and pricing the native incumbent as another candidate. No matrix built. Both repair copies persisted per opened context; all pack bytes and rows verified.

Fresh panels, each 96 distinct actual 64KiB chunks: balanced mix of source/CLDR/DEX, skewed 80 CLDR and16 ELF, single-family 96 CLDR. Two paired rotations each. Actual native stage wall and process CPU include dictionary selection, sample probes, full coding and pack finalization but exclude verification in all arms.

| Panel | Current single bytes / CPU s | Group-only bytes / CPU s | Group+incumbent bytes / CPU s |
|---|---:|---:|---:|
| New mixed | 1362760 / 5.12 | 1349882 / 3.26 | 1349882 / 6.01 |
| Skewed | 647948 / 2.39 | 643412 / 1.87 | 642149 / 2.50 |
| Single family | 398675 / 1.70 | 463602 / 1.74 | 400880 / 2.11 |

Mixed group-only actual -0.95%/-0.70% stored bytes and -36%/-22% CPU, 40 actual 16KiB probes then one complete encode per record. Extra incumbent avoids the single-family large loss but adds training, loses CPU and still modestly worsens single-family bytes. Group-only homogeneous +16.3% bytes is a real counterexample, not a cache/prototype timing artifact. Full receipts preserve varying CPU and the actual contexts opened/assigned.

Held broad default. Evidence supports a cheap heterogeneity-gated candidate on visibly mixed packs but not every pack that clusters into several histogram groups. A prospective decision rule needs fresh mixed text/text, mixed binary, varying sizes, skew and homogeneous controls, and complete native maintenance/remote lifecycle. Current coldCarry discovers the first LZRC context at pack granularity, while actual transport checks each record's named context and exact bytes; this preserves cautious fallback but a multi-context source could classify/carry suboptimally. A native multi-context writer therefore needs exact per-context accounting/coverage and ordinary repack/recall/recovery integration before acceptance. Do not infer an existing lifecycle contract from this isolated pack verifier.

Reproduce Go1.27, GOMAXPROCS=2 and ZEROS3_LZRC131_ROOT, TestBacklogMulti164 (plus reused 161 helpers). All 18 actual packs verified. No cumulative.
