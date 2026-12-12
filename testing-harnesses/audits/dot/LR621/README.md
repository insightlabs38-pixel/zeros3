# LR621: A small first delta can justify fewer trial encodes

Replay the same four-member B7 lists from [LR620](../LR620/).
Move a past same-path candidate already in that list to the first
trial. Stop only when the resulting envelope has a real base and
is at most 5%, 10%, or 20% of the literal envelope. The exact
encoder still reconstructs every tested candidate. The zstd
release history is an independent held-out family, using the
[publisher's release tags](https://github.com/meta/zstd/releases).

| Updated paths | Four-trial bytes | 5% stop bytes | Trials baseline / 5% | Worst single extra bytes |
|---|---:|---:|---:|---:|
| curl, 192 | 103,275 | 103,622 | 768 / 438 | 91 |
| nginx, 130 | 52,719 | 52,938 | 520 / 283 | 122 |
| zstd, 72 | 46,318 | 46,588 | 288 / 153 | 169 |

The conservative lane avoided 43–47% of trial encodes for
updated paths at 0.34–0.58% more logical envelope bytes.
It did not trigger on new paths. These are trial counts, not
elapsed optimizer time. No default: the held-out regression
crosses 0.5%, and selected historical bases may survive pruning.
Test per-target caps and distinct retained-root pricing next.
