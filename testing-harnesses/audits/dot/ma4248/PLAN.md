# MA4248: avoid copying an already verified chunk that cannot fit its shard

The current chunk admission path copies on a repeated sighting before
CLOCK checks its immutable shard capacity. At 1 MiB configured total,
the limit is 64 KiB per shard including its 128-byte charge, not
64 KiB of payload. Reject an oversized copy after the existing door,
throttle and retirement checks, and retain stale-epoch accounting.
Do not change the capacity, admission order, revalidation rules,
authoritative reads, shared bytes or previously admitted chunks.

Differential against unchanged offerAs: charge cap−1/cap/cap+1, large
candidate, one-touch, exact hits/copy ownership, retired tag and stale
after purge. Check signed repeated real loose/sealed chunks and the
stock fail-safe cache tests. Quantify actual clone allocations directly;
do not infer disk or service time from that. A separate follow-up may
avoid promoting an oversized span to whole, but changes read behavior
and is not part of this conservative patch.
