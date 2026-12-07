# MA505: short-only writer keeps the volume benefit without repeating large CPU losses
**Promising, not selected pending forward qualification.** Full writer and startup definitions are [byte-identical](raw/unchanged-writer.sha256) to selected MA493. Only ≤64 KiB partial requests choose the independent, publish-boundary-preserving writer. Regenerated source: 16685ef3ca45de704e52f9eadce3d1140500c669450ea73130554fc97e2424d2. 17 unchanged recipe witnesses and the existing 100 writer-boundary/terminal cases passed. 19,752 physical exact reads across the mirrored size and displaced offset panels at one runtime CPU.

* At 4 KiB, narrow plain allocated 450,597 → 192,555 B (−57.3% both processes), 561 plain 914,582 → 656,555 B (−28.2%), and 128 Zstd body −4.1%. 256 KiB and larger, including whole, effectively unchanged allocation.
* In the fixed 4 KiB middle, 16 plain CPU falls 15.5–27.4%; wide plain timings vary, and 128 Zstd shifts +3.9%/−21.5%. In the separate displaced-offset panel, ordinary CPU falls in both matched processes of all five shapes. Timings still reflect host variance; do not read these as guaranteed throughput.
* 561 whole CPU +26.6%/−12.3%, unlike the repeated increase from MA501. Large and whole matched ratios change direction, consistent with lack of per-piece code change; this is not proof of zero overhead on every machine. Narrow scope and meaningful stable bytes justify completing race, targeted codec and standalone checks.

[Matched size receipts](raw/sizes.tsv), [offset panel](raw/cpu.tsv) and raw logs.
