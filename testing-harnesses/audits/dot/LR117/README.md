# LR117: verified packing saves blocks, but retention can reverse the win
In five native snapshot histories on ext4, layout unchanged above the page layer, building a separate uncompressed concatenated page extent and a checked digest→offset/length index cut allocated blocks. All original page/hash, ordered tree geometry, and portable descriptor CRC/SHA checks ran for every selected page. The reader never used a cached page to hide corruption; it freshly read each required range.

| Native shape | Unique pages | Loose bytes | Packed bytes | Loose proof ms | Pack + fresh index proof ms |
|---|---:|---:|---:|---:|---:|
| Small | 26 | 163,840 | 69,632 | 1.37 | 1.06 |
| Stable | 95 | 741,376 | 458,752 | 32.62 | 28.58 |
| Tail changes | 150 | 1,159,168 | 671,744 | 33.00 | 28.21 |
| Spread changes | 491 | 4,071,424 | 2,576,384 | 70.62 | 54.02 |
| Full rotation | 876 | 7,229,440 | 4,349,952 | 85.84 | 74.48 |

These are data, index, and directory allocated blocks, not complete store disk usage. Timings are P4 medians, 14 trials per mode, already acquired descriptor bytes, not an end-to-end signed HTTP request or cold media behavior. The 4,096-row lanes all used 876 page reads and exactly 4,302,492 page bytes. File opens fell 876 → 2 including the fresh index; syscall counts and device block reads are not interchangeable. Full identity and exact summaries were checked; local controls reject modified or missing packed data and changed indexes.

**Retention caveat.** On the dispersed fixture after keeping only the final version, loose live data took 593,920 B. Birth-order 64 KiB packs retained 1,003,520 B; 256 KiB packs were worse. A no-lookahead run grouped pages reachable at known version 7 separately, then appended new pages from versions 8–11 unchanged. The 64 KiB anchor policy reduced the same survivor estimate to 589,824 B, close to loose. Small 128-row history remains worse than loose after keeping one (40,960 vs 24,576 B), even with anchor grouping. The retention numbers model data and index blocks without executing deletion; the initial single-extent numbers above are measured physical blocks. The simple packed layout must not be selected for active stores without a retention and fallback policy.
