# LR59: exact managed identity hashing with less per-item setup
**EFFECTIVE** for same-wire SHA-256 and SectionReader reuse; **PROMISING** for separately measured grouping under an immutable source contract. Read seven complete primary PDFs and the November Nirapod technical release. [Sources](SOURCES.md) · [Method](METHOD.md) · [Reproduce](REPRODUCE.md).
 
| Native lane (MA100+MA101 baseline) | Baseline | Reuse |
|---|---:|---:|
| Loop DEX offset table construction | 80.25 ms, 53.11 MB, 319,047 allocs | 68.26 ms, 25.08 MB, 533 allocs |
| Fossify Calendar DEX offset table construction | 35.90 ms, 22.53 MB, 131,649 allocs | 33.64 ms, 10.98 MB, 421 allocs |
| Loop DEX whole encode | 472.09 ms, 143.29 MB, 352,147 allocs | 456.19 ms, 115.26 MB, 33,633 allocs |
 
Medians from three processes on one CPU. The much clearer allocation effect is not an RSS or end-to-end service latency claim. The new patch keeps SHA-256, tag and every offset/length request unchanged. Six real DEX files (including two newly acquired Android apps) contributed 254,363 exact item digests; 205,788 would fit one SHA-256 compression block including tag and padding. Sixty-six exact complete output and component receipts across 11 authentic DEX/CLR inputs; 42 ordered read trace comparisons including ordinary induced source errors.
 
**Separate experiment:** Group up to 64 KiB with gaps up to eight bytes on an immutable masked view. Actual Loop ranges use 159,259→110 underlying reads (6,609,297→6,664,861 B, +0.84%). A local file-backed pure hashing lane went 66.48→21.91 ms; bytes-backed 33.13→22.26 ms. These are cacheable local files with no cold-device claim. Grouping changes read chronology and can skip a later source error, so no general replacement or trusted-source integration is proposed here. The prototype and negative control remain reproducible.

The file-backed grouping direction replicated on Fossify Calendar (29.95→10.84 ms) and KISS Launcher (9.76→3.20 ms), with no change in per-item digest. Independent setup ablations on Loop: hash-only 159,794 allocations / 32.72 MB; SectionReader-only 159,794 / 45.46 MB. Their timing is not reliably better on its own. The paired change has the strongest measured case.

Qualification: exact ordinary fault and alias controls passed under race, vet passed, and the single-file engine built. No complete root-suite or native-device latency claim. The no-unsafe source patch does not include the separate group prototype.
