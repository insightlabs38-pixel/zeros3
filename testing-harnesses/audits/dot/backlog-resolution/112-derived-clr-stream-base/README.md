# DF111-I1: derived CLR stream base, independent managed-family holdout

Independent DF135 owner `6a8f18084021014b79f5b379c56c77554baa746e` / engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. The prior [unit111](../111-derived-dex-stream-base/README.md) measured actual derived DEX bases. Repeat the same native physical pack/ordered recipe comparison with independent CLR managed assemblies; do not assume a DEX result applies to CLR.

Use actual public NuGet releases [Newtonsoft.Json 13.0.2, .3, .4](https://www.nuget.org/packages/Newtonsoft.Json/13.0.3) (netstandard2.0 assembly) and [System.Text.Json 8.0.5, .6](https://www.nuget.org/packages/System.Text.Json/8.0.5) (net8.0 assembly). Download pinned packages and extract DLL bytes as data only; no component is executed. Exact package and assembly SHA-256s are recorded. Native canonical CLR encode uses its existing DF111 configuration, and native repCLDecodeFrom restores each original assembly bit-for-bit.

Three arms physically write native static-enabled independent packs: raw base + raw delta; stored canonical base + native metadata + target stream delta/metadata; raw base and exact potential canonical SHA/size witness + target stream delta/metadata. As with unit111, base/metadata components use native CDC boundaries, envelopes fixed native 32 KiB pieces; no assertion of complete optimizer frame-alignment or full graph overhead. Decode native physical pack records in parsed ordered digest recipe, verify every item, and derive the base fresh from its actual read-back raw bytes, checking exact canonical identity and full original target assembly.

| Family | Raw physical pack+recipe | Stored canonical stream | Derived canonical base | Derived saving vs raw | Added base derivation CPU |
|---|---:|---:|---:|---:|---:|
| Newtonsoft 13.0.2→13.0.3 | 267,035 | 276,635 | 253,739 | 4.98% | 254 ms |
| Newtonsoft 13.0.3→13.0.4 | 376,965 | 310,820 | 287,872 | 23.63% | 172 ms |
| System.Text.Json 8.0.5→8.0.6 | 207,166 | 220,458 | 204,482 | 1.30% | 610 ms |

All three actual chronological pairs gain versus raw, and beat the stored canonical base; all base reconstruction, exact derived stream witness, target delta and native final assembly checks pass. However System.Text.Json gains only 2,684 bytes total at a first derivation cost of 610 ms (no read-rate justification). Costs fluctuate across this shared host; the conclusion is the magnitude of the storage/CPU tradeoff, not a stable throughput ratio.

## Disposition

Held derived-body architecture; this independently supports the DEX finding across another genuinely different managed format, but the original CLR concern about enough lifecycle gain to pay read cost remains real. Selective archival policy and a verified bounded in-flight base derivation result could help repeated readers, while high-read and small-benefit CLR must remain raw. Before adding native representation semantics, establish deterministic source/producer identity, graph/retirement and format compatibility, exact read-cost policy and close/retirement lifetimes. This is not evidence that all PE binaries benefit, nor a native optimizer or pack-format patch.

Complete exact source/download/physical receipts preserved. Reproduce with Go 1.27 and the pinned owner, set ZEROS3_CLR112_ROOT to the extracted DLL fixtures and run TestBacklogCLR112. All three real cases PASS. No cumulative work.
