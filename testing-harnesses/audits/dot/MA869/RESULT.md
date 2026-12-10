# MA869: what actually occupies disk after SST history expiry?
18 exact native stores covering three public release histories (curl, jq and nginx), two RocksDB writer block targets, and three authority treatments (CDC, normal recompressed-price archive policy, test-only forced SST). The original files were transformed into sorted key/value SST fixtures, not application database dumps. All retained bytes matched source, including after actual expiry (selected exactly two historical versions per store, applied exactly two) and reopen. Regular-file ext4 allocations are inode-deduplicated; logical file and chunk bytes agree on magnitude. No new engine code.

| Family / writer target | Policy admitted | Allocated disk change vs CDC, full | Latest only, after prune + ordinary reclaim |
|---|---:|---:|---:|
| jq / 4 KiB | 3/3 | +95.9% | +93.0% |
| jq / 16 KiB | 3/3 | +123.5% | +119.8% |
| nginx / 4 KiB | 3/3 | +70.2% | +62.9% |
| nginx / 16 KiB | 3/3 | +105.7% | +96.7% |
| curl / both | 0/3 each | 0% | 0% |

Forced curl amplified full bytes by 106–162% and survivors by 97–150%; normal policy rejected it. jq/nginx admission is not in itself proof of a planner defect: the planner predicts the explicitly recompressed end state, while this panel performs ordinary garbage collection, repack and compact, which can retain all-live raw packs. MA878 separates current-packs pricing, raw record residency and a real cold recompression on both sides. Do not promise disk savings from migration plus ordinary cleanup for these SST lanes. The initial dry-ledger assertion was corrected and its pre-expiry log kept separately.
