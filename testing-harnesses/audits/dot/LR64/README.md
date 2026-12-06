# LR64: encoder-only CLR projection with raw-basis replay

**PROMISING for substantial release churn, not a default.** Run real existing V3 envelopes with a raw basis, exact residual copies and bounded 16/64/256 KiB output frames. The masked view is writer-only: no target CLR inverse, no normalized basis to retain, no new wire mode. Existing compiled DF42 range execution handled the resulting programs.

| Tested history, 64 KiB goal | Stock raw V3 | Rich planner | Read-guarded 8 KiB tiles |
|---|---:|---:|---:|
| Newtonsoft 13.0.3 → 13.0.4 | 147,967 B / 5 calls | 114,855 B / 9 calls | 136,203 B / 7 calls |
| Immutable 10.0.3 → 10.0.4 | 4,026 B / 1 | 3,990 B / 2 | 3,895 B / 2 |
| Immutable 9.0.4 → 10.0.4 | 71,323 B / 4 | 58,549 B / 6 | 67,080 B / 3 |
| System.Text.Json 9.0.4 → 10.0.4 | 185,814 B / 6 | 170,343 B / 12 | 182,214 B / 6 |
| DependencyInjection 9.0.4 → 10.0.4 | 26,716 B / 4 | 24,328 B / 6 | 25,080 B / 4 |

Calls are p95 physical basis-reader requests for 4 KiB replay with compiled programs. Exact envelope bytes include native header and directory. The retained raw basis is identical within each row. V2 used five independent timing processes; tile selection was an exploratory three-process follow-up. Compare the same span: stock's achieved largest Newtonsoft span was 140,642 B; all candidate frames honor the 65,536 B cap.

- Frozen gate failed: the primary Immutable point release gained <5% with all tested 64 KiB policies, and the rich planner traded more basis requests for the large-file footprint. On the two new families, small patch releases were effectively flat; the larger System.Text.Json change gained 8.3% rich but compiled p95 grew 6.05→9.14 µs. These are in-process basis reads, not remote latency.
- On substantial Newtonsoft churn, rich reduced compiled p95 9.97→5.32 µs under memory-base conditions. Whole-frame guarding retained five calls but saved only 4.0%. Tile8 saved 8.0% at seven calls. The guard samples nine ranges per frame and is not a proof of a global read bound.
- The rich planner ran both matchers plus additional candidate pricing: Newtonsoft measured ~135 ms versus 67 ms stock, before ~122 ms target CLR mask extraction (another normalization may be needed for the writer's basis). Tile search cost more; it is not a cheap admission rule. Output read work did not include normalization.
- Exact proof: 243 V2 envelope cells over nine pairs; 257 full-checked 4 KiB positions per cell for each replay mode, plus whole replay. Separate five-process 64 KiB confirmation and three-process tile checks. Thirteen original DLLs, six freshly acquired. Closed DF42 rebase held all 138 existing native wire cells. Compare raw receipts and qualification.
- Recommendation: preserve the writer experiment and investigate a cheap churn/call predictor before any integration. Keep regular patch releases on stock raw. No engine patch or format change shipped.
