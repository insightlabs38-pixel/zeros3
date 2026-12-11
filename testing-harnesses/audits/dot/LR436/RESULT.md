# LR436: pack-order sensitivity of the recompression screen

**Decision: hold the prefix screen for mixed fully-live packs; test a distributed probe.**
Pinned native baseline DF69/70 `08fcb4bc81baa544ca6de6cd497847a66afe47a3`,
engine blob `a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`, Go 1.27.0 linux/amd64.
Each store starts with a dominant raw pack of approximately 8 MiB. Three arms:
default (skip fully live), forced rewrite, and 35% minimum-benefit prefix
screen. Compare the allocation after forced rewrite with allocation before,
and screen decisions on the dominant pack.

| Compressible region placement | Forced rewrite allocation saved | Prefix decision |
|---|---:|---|
| 0% | none | skip |
| 30%, first | 27.3% | rewrite; 6,101,888 pack bytes written |
| 30%, last | 27.3% | skip |
| 30%, striped | 25.6% | skip |
| 60%, first | 54.6% | rewrite |
| 60%, last | 54.6% | skip; left about 4.58 MB of reclaimable allocated bytes |
| 60%, striped | 53.0% | rewrite |
| 100% | 91.1% | rewrite |

The directional failures occur on near-matched physical allocations; they do
not need a change in record codec. The prefix sample reached 1,790,975
logical bytes despite a 1.5 MiB nominal probe limit. The check happens before
the next complete record, not after it. Default did not rewrite the dominant
fully-live pack. All 120 signed checks (96 ranges and 24 whole) were exact,
and each arm passed deep verification. Pack allocation is file allocation
measured in the fixture, not physical device traffic; bytes written are the
engine's repack counter. This single synthetic factorial is not evidence of
frequency in production, nor a recommendation to force recompress all packs.
