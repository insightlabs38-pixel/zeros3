# MA2887 — Verified ext4 warm and page-cache-cold reopen

Using the same naturally persisted 1,114,112-row inventory on an
explicit ext4 root, every warm sample was resident and every
advised sample was nonresident (16,440 sampled pages in each of
14 opens per lane, covering both locator runs and sampled packs).
Advice and measurement touched only test-owned files. No global
cache reset or device-cache assertion.

| Lane | Fenced CPU | Fenced wall | Fenced allocation |
|---|---:|---:|---:|
| Warm file pages | 0.915× (6/7 wins) | 0.923× (6/7) | 0.930× (7/7) |
| Advised file pages | 0.679× (6/7) | 0.810× (4/7) | 0.930× (7/7) |

Cold wall varied widely; the four wins do not establish a reliable
cold-latency gain. Warm ext4 supports the previous CPU and elapsed
direction. All 168 signed ranges and exact pack bytes matched.
