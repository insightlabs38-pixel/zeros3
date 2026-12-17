# Multipart journal debt on the consolidated engine

Native commit: `0783d062c45b808f418adeea868a4a7409053c6d`. Requalified [MA3392](../ma3392/README.md) after DF124 consolidation. Durable create-upload, write/replace-part and abort now wake an idle byte-debt worker **after** updating the in-memory state. Threshold, format, replay and acknowledgement rules are unchanged.

| Controlled run | Journal added | Bytes left to replay |
| --- | ---: | ---: |
| Incumbent, tmpfs | 17,039,365 | 17,039,365 |
| Candidate, tmpfs | 17,041,114 | 132,690 |
| Candidate, ext4 under race | 17,041,148 | 261,539 |

All use the real 16 MiB floor. The candidate ran 9,252 create/abort pairs, with matching live, adopted and independent replay state, exact retained upload and part, and clean deep verification. This is replay demand, not measured restart latency or throughput. Focused ordinary (10 groups), ext4 race (9 groups), six original checkpoint cuts, three isolated trigger tests, source identity, and both Linux builds passed. Combined gates await the next major checkpoint.

[Test output](checkpoint-multipart.log) · [Cumulative patch](df124-consolidation.patch) · [Byte-exact replay](replay.log)
