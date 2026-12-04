# MA4: locator maintenance, ordinal merge, and physical scrub

**Verdict: EFFECTIVE, with four independent performance findings and a defensive follow-up.**
Source Q1 tested `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`, closed at `07639e8`.
DF32 `088b385` is active, not a benchmark baseline. Duet F18 studies optimizer search and is not overlapping.
No format, data durability, full-digest verification, or default behavior was changed on the audit branch.

| Finding | Native measurement | Bound on the claim |
| --- | --- | --- |
| MA4-001: reuse a streaming run cursor's row buffer | 65,536 distinct keys: scan allocation 5,030,160 → 819,488 B/op and 65,828 → 34 allocations. At 16,384 keys the paired median scan was 17% faster and merge was 14% faster. | Large scan and fsync-inclusive merge wall-time pairs were noisy; allocation reductions persisted. |
| MA4-002: index run binding by inventory slot | 512 covered packs: 18% lower paired bind latency and 32% fewer allocated bytes. With zero named runs, 512-pack bind 42.6 → 4.2 µs (91% paired reduction). | Measures warm native binding only; no whole-store open claim. The 64-pack covered lane had one slower pair. |
| MA4-003: specialize the root sift in ordinal spill merge | 65,536 physical rows: 37%, 55%, and 59% lower paired latency at 2, 8 and 32 spills. Same allocations and order. | Opt-in DF14 builder only. Measured merge consuming real spill files, not total build, storage, or default DF21 merge. |
| MA4-004: allocate physical verification scratch by validated pack geometry | Small raw pack: 1.59 → 0.28 MB allocations, 82% lower paired latency. At 2,048 raw records and 256 independently compressed records: 28% and 8% lower paired latency respectively. | One sealed pack per scan, warmed file cache, no disk-cache eviction, concurrent/RSS or remote claim. |
| MA4-005: check a run cursor's initialization status before selection | Defensive patch checks status before publishing any compaction output; primary scans start a failed cursor from existing rebuild. | Source-level follow-up to MA3-004. No dedicated fault reproduction or correctness severity claim; normal lifecycle and existing defensive recovery suites passed. |

## Coverage and decisions

- **6132–6539:** manifest names, prune/rebind and bounded build. Names/snapshot precedence are unchanged. Single inventory index is used for descriptor accounting; first-seen run and uncovered file order remain unchanged; empty bind clones inventory because the caller writes hints. The manifest's immutable-name assumption remains essential. No view cache added.
- **6540–7015:** spill/repair/purge planner, lock ordering and publish. Manifest is synced before the immutable state swap; old readers keep their descriptors. Streaming scratch is strictly cursor-owned and never returned as row storage. Revisit owned temporary run cleanup and sustained background work separately, not as latency claims.
- **7016–7392:** pack hints, inventory and scrub. Reviewed byte budgeting/resume, bounded diagnostics, exact peer digest/length and staging proof. Staging still verifies the original pack identity and syncs before/after publication. Verification changes the size of scratch, never the order or coverage of records, hash checks, or I/O errors.
- **7393–7903:** V2 tags and generation binding, ordered iteration, fallback, checksummed section layouts. Exact validation stays; no proposal to merge these research profiles into default runs. Disk-generation mixing is fenced from normal run maintenance, not a second tested bug.
- **7904–8113:** ordinal mapping, full digest check, snapshot-scoped FDs, fallback and external merge. Specialized heap retains tie ordering and cancellation; per-record random reads remain an open issue on opt-in ordinal range scans. A full successor design must avoid amplification and retain sorted enumeration.
- **Ancillary reads:** cursor init and scan (5890–6085), `verifyPackFileReport`, `decodePackPayloadD`, `packUsagesForState`, ordinal final writer, DF14/DF18/DF21. No double counting of ancillary declarations. Continue with LR3 on cross-run routing; exact comparisons must preserve every candidate run under overlapping copies and snapshot retirement.

## Evidence

Five alternating A/B pairs per lane, Go 1.27.0, Linux/amd64, EPYC 9V74, GOMAXPROCS=4; reported latency effect is the median of paired ratios. Fixtures are native sealed packs with deterministic SHA-256 or immutable sorted spill files. [Summary](raw/summary.tsv) links to the benchmark names in the raw logs.
Seven focused tests passed on baseline and each isolated candidate (42 top-level passes including baseline). Exact copies, entire primary enumeration, readback bytes, spill equality, early consumer termination, lifecycle/reopen, and the existing bounded physical scrub regression are covered. Each version reapplied to a clean immutable worktree and matched its tested engine bytes. No full suite, race, fuzz, saturation, source map regeneration, or signed object-level throughput result claimed.
