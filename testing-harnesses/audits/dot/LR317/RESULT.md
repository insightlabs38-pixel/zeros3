# LR317: ext4 file sharding buys no repeatable improvement

**No layout change.** This is a file-per-object geometry replay, not a native engine write, disk-cold test, or power-loss test. Flat and alias use the exact same algorithm. The 16- and 256-way arms distribute hash names by prefix, not by actual traffic classes. Five loads in each arm leave byte-identical page checks and the same payload-block totals at every size.

| Files | Flat directory disk bytes, A/A | 16-way | 256-way |
|---:|---:|---:|---:|
| 512 | 36,864 | 69,632 | 946,176 |
| 8,192 | 512,000–516,096 | 651,264 | 1,052,672 |
| 24,576 | 1,581,056–1,585,152 | 1,728,512 | 2,445,312 |

At 24k, 16-way enumeration + physical stat medians 54.74/58.00 ms straddled the flat A/A range 53.15–62.62 ms. Direct 2,048 checked opens + positioned reads took 41.97/43.93 ms versus flat A/A 39.02–48.93 ms. No repeatable benefit over faster exact controls, while directory bytes increased 9.0–9.3%. At 512 files 256-way spent an additional 909,312 directory bytes, 8.67% of the payload allocation; it was nearly 2x slower on census. Preserve all rows, not a favorable single case. Userspace maintained no new sharding manifest or metadata.

[Kernel ext4 documentation](https://docs.kernel.org/filesystems/ext4/directory.html#hash-tree-directories) separates indexed lookup from full iteration (HTree only when enabled); no claim the mount used it on every directory. [MOST FAST'26](https://research.cs.wisc.edu/adsl/Publications/most-fast26.pdf) Sections 3.2–3.3 and Table 3 price fixed-size segment-allocated metadata, offering a better path to fewer files only if chargeable hole waste and lookup amplification are measured. ZeroS3 cannot infer the paper's local device-balancing benefits. [ATC'25 Open CAS case study](https://www.usenix.org/system/files/atc25-duan-shaohua.pdf) Sections 3 and 5 motivate an explicit cache-versus-authority distinction. ZeroS3's read-through replica isn't write-back authority; a future index must be disposable, fail back to verifiable remote reads and not be counted as reliable allocation without an independently checked lifecycle. This replay has no persistent index or reliability claim.
