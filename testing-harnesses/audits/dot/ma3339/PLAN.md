# MA3339: Qualify active transaction candidate indexes on DF103

A segment validated for transaction discovery can record eligible
magic positions while the existing hash verification already sees
the payload bytes. Still read and authenticate every actual candidate.
Do not collect hints for unrelated scans. If a previously cached
ordinary scan has no hints, reuse it with the incumbent prefix
probe instead of rehashing the segment. Keep every valid-prefix,
changed/missing file, shared-open and recovery check.

MA3328 removed 449 independent prefix reads in its real sample
with roughly 2 KiB of extra allocation, not a store-open latency
claim. MA3336 found the relevant DF103 declarations exact. This
stage requires actual native fallback and shared-recovery tests,
normal/race, producer, inverse and both Linux builds on DF103.
