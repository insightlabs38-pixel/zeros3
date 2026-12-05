# LR29: Exact Zstd range restart

**Verdict: EFFECTIVE for request-scoped allocation; no new wire format or storage policy recommended.**
MA40's direct checkpoint control indicated high 4 KiB setup allocation. The actual service has a different route: repOpenEnvReader -> repRangeReader -> repSeekRead -> zsSeek. We tested that reader with valid SHA-addressed metadata and ordinary compiled archives, then exercised real construction and signed stores separately. No persistent/wire change is needed for the two selected read-side candidates.

- **Only initialize for overlapping requested model blocks.** The first-half explicit mixed nginx range went 28.47→0.55 MB/query across three pairs. Fully modeled and fully explicit controls did not move.
- **Bound the dense predecessor ring by actual loaded-and-replayed plaintext span.** All nine early modeled cells saved 30–57% allocation. Early nginx examples 28.56→12.31 MB and 29.89→15.21 MB. The two middle/late modeled nginx cells kept the full size class and did not improve. Requests keep the same exact hash domain, candidate chain and maximum window.
- **Sparse heads are not the default.** They saved another 47–63% allocation in the early nginx examples but took 42–161% longer in the paired loops. They did nothing when warm-up spans approached the full window.
- **Selective explicit units are workload-sensitive.** A 5% packed-unit price allowance reduced weighted modeled reach by about 2%, 4%, 40%, 2%, and 11% across five corpus/encoder cells. It replayed all original bytes, but this is an offline price and reach result, not a broad engine default.
- **Independent frame control has real storage cost.** Recompressing the five plaintexts in independently seekable 16 KiB frames cost 19–59% more exact archive bytes than the same encoder's whole-stream baseline. At 1 MiB the overhead was 0.5–7.6%. These external files are not original-wire replacements.

See SOURCES for six complete primary texts, four saved from the cloud browser, and DESIGN for exactness and transfer limits. Native proof includes 801 original-byte range checks per lane, comparing traces as well as bytes, with both Go net/http encoder holdouts.

The 24-bit request-relative control saved 6.29 MB/query (18.3–18.4%) on both middle/late modeled nginx cells, but one cell was consistently slower (13.3% median) and the other was inconclusive. Preserve it as a memory-constrained alternative, not part of the default recommendation. Sparse map heads similarly saved memory but were materially slower, up to 161% on an early nginx cell.

A frozen 5% packed-unit budget for selected explicit operations improved the volume-weighted model-reach proxy by about 2% Lua, 4.5% nginx and 40% Zstd source; held-out encoder levels improved 2.4% and 10.8%. This is a price-and-reach simulation with a complete exact replay proof, not a physical-pack result or an adoption claim. A single algorithm-wide policy is not justified by the varying results.

Three independent fresh ext4 stores per lane measured actual allocation growth during normal native construction. Explicit units grew Lua from 1,662,976 to 1,875,968 B (+12.8%) and Zstd source from 4,665,344 to 5,107,712 B (+9.5%). Nginx's modeled lane was admitted; its all-explicit lane exceeded the existing projection budget with no new allocation. These are construction footprints, not post-GC retention. Exact ranges and whole replay passed where construction was admitted.

The retained dense ring passed the focused race run (414 exact native reads), three ext4 construction repeats, the existing reach feature checks, 48 authenticated scratch-store operations with deep verification, and the standard-library single-file build. Signed reads were a correctness gate, not a paired latency benchmark. The standalone source and binary identities and bounded-scope qualifications are preserved.

All twenty external framed archives passed whole-file plaintext reconstruction and 120 additional index-selected 4 KiB reads (including boundary crossing). This validates the physical framing control without claiming original compressed bytes or service speed.

For integration without the full MA40 series, the separate range-only patch applies cleanly to original DF38 and independently matched 801 range reads and their traces across the discovery and holdout inputs. The signed and race qualifications above apply to the composed source, not this standalone variant.
