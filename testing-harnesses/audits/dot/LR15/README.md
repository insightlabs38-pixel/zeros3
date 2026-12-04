# LR15: pack snapshot pages before adding another codec

**PROMISING for raw packing on block-allocated storage; NEGATIVE_WITH_EVIDENCE for a general compression/lookup default.** No engine or format change. The [nine full sources](SOURCES.md) informed the experiments, but the strongest baseline was already in ZeroS3: content-conditioned cuts, front-coded keys, typed dictionaries and verified native page digests. All candidates retain the original page digests and reconstruct the exact canonical portable frame.

| Whole authentic archive-derived scope | Raw packed logical bytes vs native | Raw packed allocated 4 KiB model | Gzip-packed logical bytes | Gzip-packed warm point cost |
|---|---:|---:|---:|---:|
| Go (14,476 rows) | +0.83% | −35.36% | −5.30% | 3.99× |
| Kubernetes (26,198) | +0.82% | −34.64% | −8.15% | 3.92× |
| CPython (4,768) | +0.88% | −36.08% | −4.47% | 4.42× |

Raw packing saves allocation rounding, not logical bytes. The full address directory and its independent expected 32-byte hash are charged. No compression-only candidate met the frozen general gate. Independent 256-row gzip JSON blocks were 17–20× slower for point lookups in these specific controls and used more logical bytes than native pages across the main archive-derived shapes. Whole portable gzip is a separate full-decode control, not a point-read competitor.

**Actual local files.** Native 64/512/2,048-row captures went through the engine's paged snapshot implementation. Packing exact uncompressed pages cut allocated file blocks by 60%, 39%, and 36%. Paired warm local point timings improved 24%, 21%, and 17% despite identical body bytes read. Packed gzip cut more blocks at 512 and 2,048 but was 2.9–3.1× slower. The packed portable descriptors were checked byte-for-byte; ordinary same-store signed restore created and verified all 64 and 512 destination objects against exact expected content hashes. These are local files on one Linux filesystem, not cloud deployment or crash claims.

**Retained epochs.** Native page identities survived a first-key insert at 97.5–98.9% and dispersed edits at 72.8–78.0%. Joint raw packs of the exact native pages still reduced aggregate rounded allocation about 35–37% across all six two-epoch cases, while preserving identities and reuse. This is jointly retained bytes with a paid directory, not append latency or a claim about file-GC behavior. No old snapshot was mutated.

**Attribution and repeatability.** Across six independent native boundary keys per real family, the worst modeled 4 KiB savings stayed 32.9–34.3%; median ~35%. Actual files loaded from the authentic archive-derived scopes gave 19–33% lower paired warm point times versus reopening individual pages. Keeping all 80–268 native page files open mostly reproduced that speedup; packing used one retained handle. Slicing immutable packed bytes in memory removed most of the apparent earlier CPython slowdown (−3.2% vs native memory control), which came from allocating and copying per ReadAt in that benchmark. None of these tests used mmap or a cold-device reset.

**Compression follow-up.** Reusing Go's gzip state and bounding output did not close the uniform lookup gap. Four decoded cached pages reduce physical reads on very local queries, but the equally cached raw path is the stronger comparison. Neither new metadata format nor native compression is promoted. The narrow engineering opportunity is a packed backend that preserves stable per-page addresses, then qualifies directory durability and reclamation separately.

[Gate](FROZEN.md) · [Reproduction](REPRODUCE.md) · [Raw evidence](raw/). Three targeted race tests passed; both simulated store-boundary geometry and physical access followups independently rechecked full portable identity. Native point traversal here is a lab exact checker, not a claim that the current release exposes the benchmark's point API.
