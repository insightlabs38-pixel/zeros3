# LR808 — Hold physical sharding for pack inventories

Priced directory layout alone on the actual filesystem with
release-derived immutable files hardlinked into three lab layouts.
Enumerated names and randomized point bytes matched exactly. Report
charges actual allocated directory blocks, not data payloads or
filesystem inode-table reservation.

| Files | Layout | Directory bytes | Full scan CPU | Warm point CPU |
|---:|---|---:|---:|---:|
| 4,096 | Flat | 454,656 | 1.000× | 1.000× |
| 4,096 | 16 prefixes | 634,880 | 0.945× | 1.011× |
| 4,096 | 256 prefixes | 1,052,672 | 1.180× | 1.046× |
| 32,768 | Flat | 3,788,800 | 1.000× | 1.000× |
| 32,768 | 16 prefixes | 3,870,720 | 0.829× | 1.056× |
| 32,768 | 256 prefixes | 5,074,944 | 0.773× | 1.279× |

Large scan CPU improved all seven pairs with sharding, but no prefix
layout consistently improved randomized opens; 256 prefixes lost
point speed and raised directory space. Unlike the kernel-level
learned directory research in [PLAN.md](PLAN.md), this model cannot
skip the extra userspace pathname component. No new on-disk layout.
