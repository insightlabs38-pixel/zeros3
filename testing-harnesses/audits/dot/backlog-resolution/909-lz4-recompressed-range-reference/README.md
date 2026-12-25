# Unit 909 LR48 compressed cross-version original-range read tradeoffs
After 907 real compressed archive storage benefit, use exact original DF167 six complete actual LZ4 release frames (three each Go/ELF) in separate original-compressed vs native plaintext+recipe+index stores, all three versions per store. Explicit actual native recompression, physical packed codec counts, original source/canonical component/index bytes and every complete original replay plus full native deep. Actual fresh store range request mode0 full native recipe replay sliced, mode1 verified exact test-only index + per-block reproduction, mode2 native original compressed direct read. Four profiles (4KiB middle, 64KiB boundary crossing,4KiB tail including checksum,full), two rotated triplets per genuine version, exact original bytes, actual native pack StoredBytes and ReadAt counts/CPU/alloc (no physical device/network claims). Verified index still test-only, no new format, weakened header/footer proof or production policy. Determines real range cost after native compression rather than extrapolating 896 raw packs.

## Result
# Unit 909: real recompressed LZ4 canonical archive read tradeoff (held conditional)
Actual three complete real versions each of Go and ELF, exact original compressed bytes and native deep verification in both independent stores. All 144 actual fresh-open range arms passed. Actual compressed pack byte totals from this one-shot recode differ from incremental 907; both experiments retain their physical results. Median across 3 versions × 2 reps per family and range, native stored bytes and total CPU:

| Family / range | Full canonical replay | Exact block index | Original compressed direct |
|---|---:|---:|---:|
| Go / 4KiB middle | 1,395,148 B / 101.2ms | 58,978 / 2.15ms | 65,262 / .59ms |
| Go / 64KiB boundary | 1,395,148 / 108.6ms | 197,359 / 7.55ms | 144,792 / 1.10ms |
| Go / 4KiB tail | 1,395,148 / 95.5ms | 41,880 / 1.39ms | 61,090 / .37ms |
| Go / full | 1,395,148 / 107.4ms | 2,706,608 / 110.5ms | 2,296,891 / 12.0ms |
| ELF / 4KiB middle | 1,452,592 / 184.6ms | 52,306 / 3.21ms | 94,925 / .77ms |
| ELF / 64KiB boundary | 1,452,592 / 96.4ms | 161,926 / 4.19ms | 158,716 / .94ms |
| ELF / 4KiB tail | 1,452,592 / 94.2ms | 46,890 / 1.34ms | 9,069 / .32ms |
| ELF / full | 1,452,592 / 90.2ms | 2,792,911 / 101.8ms | 2,176,159 / 16.2ms |

Canonical range index cuts full reconstruction cost markedly on small ranges; original compressed direct still wins every aggregate CPU lane, and ELF tail reads amplify packed bytes. Full original direct is 5.6–9× faster than canonical replay. A cold representation could rationally trade substantial physical storage reduction for slower occasional reads; not a default and not a new format. Next separate investigation should price measured retention and access frequencies, then test an exact full replay allocation-reduction path before any native representation integration. No physical disk or remote network throughput claim.
