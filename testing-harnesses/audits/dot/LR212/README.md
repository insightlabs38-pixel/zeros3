# LR212: can causal lifetime placement justify more open groups?

**Complete, bounded historical counterfactual.** [DOGI, FAST 2026](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf) uses estimated invalidation time for placement and tests the penalty of the wrong separation. [DisCoGC, FAST 2026](https://www.usenix.org/system/files/fast26-bian.pdf) motivates pricing contiguous reclaim separately from live bytes copied. [ByteTier, FAST 2027 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-huang.pdf) provides a separate production example of physically aggregating writes; its performance/capacity pools and durability protocol are not transferred here.

Acquire only Git commit/tree history (96 first-parent commits and 464 KiB of metadata, no blobs) from the closed DF48 pin below. Drop the shallow boundary. Compare 212 older and 371 held-out file-change events across chronological, last gap, mean of three gaps and known-window-future placement. Charge each event either 512 modeled bytes or a fixed size by file class. Keep the same 70% compaction threshold and separate rewrite stream. Each window starts from an empty model, holds mutable paths only, and is **not** an S3 request or production record trace.

| Held-out all paths | Group target | Prior bytes carried | Bytes remaining |
|---|---:|---:|---:|
| Flat, chronological → last gap | 4 KiB | 46,592 → 31,232 | 145,920 → 146,944 |
| Flat, chronological → last gap | 16 KiB | 50,176 → 14,848 | 153,600 → 167,424 |
| Shaped, chronological → last gap | 16 KiB | 93,696 → 73,728 | 306,176 → 298,496 |
| Shaped, chronological → last gap | 64 KiB | 195,584 → 99,328 | 309,248 → 340,480 |

Lifetime separation can reduce copying while leaving more bytes in open groups. At the shaped 64 KiB knee the known-window-future arm carries zero bytes but leaves 371,712, more than the baseline. It is not a global oracle for a constrained system. No default selection: test native duty cycles and close pressure before claiming a storage win. Preserve age policies as a controllable ablation for richer traces.

Reproduce in a local repository with enough first-parent history, pin 3ab035dd3ea4498716bac3b1bdce51359120dfa5: run lr212_causal_group_placement.py REPOSITORY PIN with --charge flat or --charge shape. No blob fetch, branch mutation or path names in output.
