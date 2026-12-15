# LR951: postorder-style witness has a wide-key residency cost

[Design and literature](PLAN.md). The native writer emits all leaves
before parents. Verify actual emitted page images with a bottom-up
witness: independent hash/uniqueness, full ordered row comparison,
child identity/order/count, and exactly one remaining root covering
the full row interval. Stock logical traversal succeeds when a valid
physical frame list is reversed; our path needs stock fallback.

| Native-encoded fixture | Pages | Raw payload one extra pass touches | Peak witness first-key bytes |
|---|---:|---:|---:|
| 377 repository paths | 8 | 34,507 | 143 |
| 8,192 high-entropy keys | 151 | 883,604 | 4,704 |
| 8,192, 512-byte field | 155 | 945,036 | 78,450 |
| 8,192, 3,500-byte field | 420 | 3,801,640 | 1,376,312 |

All four geometries passed ordinary/race with identical receipts.
Raw witness key bytes omit map and allocator costs; raw payload
is not device bytes or time. On very long keys the all-leaves-first
layout makes retained first keys substantial (1.38 MB and 392
outstanding summaries). Do not promote a global one-pass path.
A short-key budgeted path would still require measured on-disk
benefit, exact fallback for valid reordered archives and checkpoint
binding unchanged. Scratch reuse is independent and lower-risk.
