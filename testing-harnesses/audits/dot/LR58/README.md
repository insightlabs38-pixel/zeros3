# LR58: sparse, independently verified SST metadata
**PROMISING, not a production change.** Six complete primary papers, two author supplements and two implementation references informed separate warm, cold metadata, and actual cold-open replay experiments. All code is disposable and the existing authentication contract is unchanged.
 
## Actual 4 KiB middle reads
Local CPU with three independent Go processes on one pinned CPU. Metadata file is reopened/read, but OS cache may be warm. Authentic decoded component data comes from memory. The stock reader uses the MA99 patch. Timings and prices are distinct measurements.
 
| Table and form | Stock | Packed 64-block frames | Packed 1024-block frames |
|---|---:|---:|---:|
| 15,817 Snappy blocks, UKV: local time | 1.488 ms | 0.299 ms | 0.488 ms |
| Snappy: allocated bytes | 2,811,544 | 593,288 | 731,712 |
| Snappy: metadata storage | 178,910 B (stock pack price) | 223,778 B (+25.1%) | 178,586 B (-0.2%) |
| 8,187 NONE blocks, UKV: local time | 1.043 ms | 0.287 ms | 0.438 ms |
| NONE: metadata storage at 1024 | 130,670 B (stock pack price) | see raw | 127,519 B (-2.4%) |
 
The Snappy 256 case was 0.380 ms and 191,031 B (+6.8%). The 1024 case reads about 82.8 KiB of metadata on the eight-query Snappy matrix, versus 285,544 raw bytes in the original recipe. Its average 2.63 reading calls span root and frames; remote costs are unknown. Sizes compare a complete standalone shadow bundle with the stock recipe under native isolated pack pricing. Shared store retention, per-object envelopes, replica overhead and signed serving are not claimed. Smaller 455-block tables leave less room to amortize a directory, and a small RocksDB case did not save storage. See raw/native-shadow.tsv, native-pack-prices.tsv and shadow-packed-bench-summary.tsv.
 
## Other measured directions
- Warm verified recipe: reusing only a parsed root took 155 µs; adding a declared-size map and stride-64 checkpoints reached 45 µs (41,656 B/op) vs 1.592 ms on the deep Snappy input. The retained state alone has a 3,297,656 B floor; this is not a recommendation to cache every parsed root. Size/fault checks remain in the path.
- Metadata-only projection: 1,026 cells and 62,586 query starts across 24 extracted native forms. At Snappy UKV stride 256, best two-level 21,648 B total / 1,645.5 B cold metadata versus 21,328 B / 5,294 B for one level; roughly 3.57 vs 2.79 calls. This is not a complete recipe and cannot serve a real range by itself.
- Native shadow: seven genuine producer files, 252 candidate layouts, 2,016 exact byte/range checks, identical observed component fetch/stat traces, and touched-frame corruption refusal. The separate warm test checked 320 native pairs. Focused native race, vet, and projection fuzz (92,741 executions) passed.
 
The adopted prototype only trusts its new directory after complete producer validation, binding root to the source digest and limits. It never trusts partially read legacy recipes. Unlike the old contract, corruption in an untouched frame need not fail an unrelated read. A production design needs an explicit format and failure-boundary decision, plus cache and remote lifecycle qualification. Leave the default untouched.
