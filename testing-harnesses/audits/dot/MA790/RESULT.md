# MA790: Bounded sealed-history verification scratch — qualified

Standalone review patch on exact closed DF63. Existing worker scratch is set to the largest described segment, bounded by the original 1 MiB cap. Actual file stat, whole segment and trailer SHA checks, existing index parsing, and replay cannot be bypassed by the size hint. No file or seal policy changes.

[Native screen](SCREEN.md): allocation bytes during checkpoint-free reopen fell 60.1% with one small sealed segment and 38.9% with eight. Real 1.78 MB segment and unsealed controls were neutral in bytes. Warm CPU medians improved on the small fixtures; the large case measured 1.042 with run-to-run noise. This study measures transient allocation, not a process-wide memory limit or production latency.

Five focused amd64 race tests passed: exact several-small-segment replay, seal round trip, normal seal integrity failure handling, limited reopen inflation, and producer identity. Exact zero-fuzz reapplication reproduced qualified source SHA-256 `48b41ab91085c786ded0e45148b65e3d83885f8cfe143fdaa718f021223efd0c`. No full suite or production merge.
