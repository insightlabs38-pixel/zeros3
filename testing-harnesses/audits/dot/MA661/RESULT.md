# MA661: signed concurrency and existing disk-cache behavior
The private MA660 candidate passed Go's race detector on six concurrent signed clients at each of four ext4 caps (2,304 exact responses). The pinned writer/forget/close test and existing restart, eviction and DF55 verified-stream seeding also passed. The existing restart test observed 149 warm disk hits and zero backend GETs; the proof-seed case used 18 GETs for six packs. These tests do not qualify low-space cleanup, unsuccessful writes, or crash-time ext4 persistence. MA660 remains a private experiment, not a selected engine patch.

The exact source is the MA660 generated arm with the checked-in MA661 test installed alongside its existing DF55 tests. See the raw log and filesystem receipt.
