# MA853: structural Git saves measured file blocks on overlapping pack families
Ordinary **representation-only** migration admitted 8/8 hash/delta variants and 6/6 natural release-pack variants. Fresh native CDC and representation lanes underwent the same local garbage/repack/compact sequence. All current objects and ranges matched and deep Verify passed. The forced-proven comparison produced the same settled block counts as the ordinary planner.

| Cohort | Reclaimed CDC file blocks | Reclaimed representation file blocks | Physical file-block saving |
|---|---:|---:|---:|
| Git/Libarchive hash+delta variants | 2,441,216 B | 1,531,904 B | 37.2% |
| Unmodified curl/jq/nginx paired formats | 10,678,272 B | 6,299,648 B | 41.0% |

Counts are allocated regular-file blocks reported by ext4 (skip transient tmp and exclude filesystem/directory overhead). Apparent file lengths were 2.42→1.46 MB and 10.65→6.25 MB. This is evidence for specifically overlapping Git packs, **not an arbitrary archive** or data-reduction ratio vs generic delta enabled.

### Delete is not expiry
Removing the visible OFS keys did not reclaim those bytes in either arm. Historical versions were still eligible live roots; all 8/6 native authority records remained visible to the accounting after reclaim. `ref-only-reclaimed` in the raw log names the *current visible keys*, not expired history. A separate test explicitly prunes old versions before pricing the settled footprint. [All receipts](raw/storage.log).
