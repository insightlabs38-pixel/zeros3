# 154: Native plan-cache compression-level economics

DF24/28 cache write/storage tradeoff. Held negative for broader DEFLATE level change. Exact owner DF139 `8c8941471b643db3f833a6246fb3f0795041c396`, engine `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`. Actual native source and ELF 3x3MiB independent families, real native optimizer cold/warm plan exact and cache hits verified. Read original actual small segments through native loader and separate entry files through native envelope verifier. Recompress every original exact raw payload at levels 1/3/6/9 using native pooled flate writers; check exact independently decompressed SHA. Level1 reproduces original payload lengths. Four rotating trials. No native modification or weaker cache semantics.

Source: 18 entries, raw482,993B, actual native compressed477,631B, allocated491,520B. ELF:16 entries, raw1,424,780B, payload851,971B, allocated868,352B. Model separate 4KiB allocations and grouped entry framing; actual level1 modeled allocation differs from native real total by one block in each cohort. Treat other levels as modeled allocations, not actual alternative store sizes.

| Cohort | Level | Payload B | Modeled allocated B | Median compression ms |
|---|---:|---:|---:|---:|
| source | 1 | 477631 | 487424 | 2.09 |
| source | 3 | 477523 | 487424 | 2.98 |
| source | 6 | 475010 | 487424 | 2.97 |
| source | 9 | 433855 | 450560 | 11.73 |
| ELF | 1 | 851971 | 864256 | 8.54 |
| ELF | 3 | 840720 | 864256 | 11.29 |
| ELF | 6 | 820605 | 839680 | 16.22 |
| ELF | 9 | 766311 | 786432 | 133.56 |

All levels decode to exact original cache entry bytes. Higher-level compression saves no modeled allocation at level3. Level6 ELF -2.8% at about1.9× compression wall; source no block gain. Level9 saves ~7.6/9.0% modeled allocations but costs 5.6/15.6× compression wall. Actual plan-cache payloads already include strongly coded components. Retain current native BestSpeed rather than spending more first-pass CPU for limited disk relief. Different exact geometry codecs or entry evictions remain separate questions; no claim about overall optimizer timing because compression leaf was isolated. Reproduce with exact engine Go 1.27, code here, ZEROS3_LZRC131_ROOT matching source.sha256; `go test zeros3.go zeros3_backlog_cache154_test.go -run '^TestBacklogCache154$' -v`. Both native cohorts pass.
