# LR872 · Plan-cache block pricing is worth an actual bounded test

Verified curl, CMake, and libarchive source members generated ten
production cache scopes. Each scope's full optimizer graph matched
its first exact graph on every repeat; current objects also checked
out exactly. The trace contained 169 priced entries: 119 occupied one
4 KiB block, 24 two, 20 three, and six four.

| Equal budget | Stock-model hits | Density-model hits | Stock/density modeled writes |
|---|---:|---:|---:|
| 32 KiB | 3 | 12 | 236 / 204 KiB |
| 64 KiB | 6 | 20 | 468 / 416 KiB |
| 128 KiB | 11 | 41 | 920 / 840 KiB |
| 256 KiB | 45 | 71 | 1,620 / 1,688 KiB |

Each column serves the same 602 recorded gets. Density used the
existing kind rank divided by rounded block bytes, with no fitted
weights or lookahead. Cached feature hits at 256 KiB fell 29→18 even
as option hits increased 9→41. The cost of those misses is not equal;
the rule also wrote more at 256 KiB.

This is a fixed-trace counterfactual, not a native-policy speed result:
a miss can create extra work that the trace's original hit suppressed.
[MA3193](../ma3193/PLAN.md) tests actual dependent recomputation, both
with and without equal-rank displacement. No default change.

At the supported 1 and 2 MiB budgets, this replay fit within
1,028,096 bytes and both policies were identical: 386 hits, 216
misses, 1,028,096 block bytes written, and zero evictions. The
32–256 KiB screen is deliberately below the public MiB setting's
minimum useful budget and is not evidence for changing its default.
