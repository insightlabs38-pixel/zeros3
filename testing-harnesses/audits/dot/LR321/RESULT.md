# LR321: cross-file priming transfers to sources, but the caps don't bite

Native LZRC, 192 exact curl/nginx/jq files in 3 independent release families. All five variant layouts passed two repeats (1,920 root checks with native LZRC and byte comparison). Global components paid once, 64 B extra framing and 12 B routing per dependent root. These are archive-member roots, not a native optimizer/whole-store comparison.

| Family | Standalone → paid global bytes | Shared decoded bytes | Worst cold whole-file bytes, alone → global |
|---|---:|---:|---:|
| curl | 116,605 → 96,306 (−17.4%) | 1,885 | 14,043 → 14,511 |
| nginx | 153,566 → 141,260 (−8.0%) | 6,696 | 9,133 → 10,686 |
| jq | 135,458 → 128,408 (−5.2%) | 5,706 | 12,038 → 13,478 |

At 16 and 64 KiB every charged component matches the unrestricted reference exactly: no conclusion about reducing F25's real 206–475 KB components. Clusters further reduced maximum decoded bytes to 1.1–2.4 KB but cost more total bytes than global in all three; no case justified new routing complexity here. A deterministic one-third deletion shadow still leaves every used global component pinned, costing 936/2,029/1,611 bytes respectively, while surviving root payload totals stay below independent control. No real prune, storage allocation or device latency claim.

**LIMITED sizing evidence, useful positive mechanism.** [LR322](../LR322/PLAN.md) increases up to 240 distinct source members and adds changed-only adjacent release roots with duplicate bytes excluded. The separate changed-version lane cannot establish a gain over a native delta path.
