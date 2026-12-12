# LR680: reframe exact sealed bytes instead of copying tiny blocks

Build 24 real explicit tiny seals. In offline clones, compare
copying compressed blocks with asking the existing native writer
to reframe the same source into 4/16/64/256 KiB logical blocks.
No format change. The prior checkpoint SHA state, complete logical
journal, deep verify, reopened survivors and all older cursor fields
match in every arm.

| Candidate | Serialized B | Real allocated history B |
|---|---:|---:|
| Stock tiny seals | 50,353 | 102,400 |
| Copy original blocks | 46,489 | 53,248 |
| Reframe 4 KiB | 46,461 | 53,248 |
| Reframe 16 KiB | 44,092 | 49,152 |
| Reframe 64 KiB | 44,518 | 49,152 |
| Reframe 256 KiB | 44,881 | 49,152 |

This time 16 KiB and larger reframing did not inherit the
copy-only older-cursor slowdown; repeated warmed-check wall time
was .44–.98× stock across the sampled anchors. Fewer decoded blocks
could explain it, but the test did not isolate that cause. Copy/4KiB
was slower in most samples. The incremental physical gain beyond
copying is just one ext4 block. This is one small explicit-seal
fixture; LR681 measures real source inputs and fresh cursor opens
before any broader recommendation.
