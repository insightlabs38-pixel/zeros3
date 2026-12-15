# MA3371: one qualified DF103 prune bundle with exact-point planning

Standalone DF103 engine `32ad46c617bd15d29eb87969731c90b55abb63a3`.
Compose MA3358's durable write path and the MA3368 planner on
one pristine DF103 source. This includes the broad ordered
validator and protected exact-key lookup. It excludes the
experimental age-only rules and archive prefetch.

Real published namespace reopen: protected point and prefix
plans made zero frames, followed by eight sparse frames.
Current object bytes and retained archive order matched after
another reopen. Nine native ordinary/race groups passed with
snapshot, memo, purge and checkpoint controls; exact inverse,
producer, Linux amd64 and Linux arm64 passed.

Prefer this single bundle if taking both planning and writes.
Do not stack earlier stamps. Measurements on individual
components are not a combined throughput claim.
