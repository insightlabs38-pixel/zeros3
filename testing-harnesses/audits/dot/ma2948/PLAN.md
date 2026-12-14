# MA2948 · Qualify per-durable-batch retirement with one final dir sync

Start from MA2931 and gate on the physical MA2945 holdout. Preserve
group cuts, original upfront validation, each record's bytes and
group fsync/index publication. Unlink only the already durable
equivalent legacy records; sync affected shard directories once
afterward. Keep stale/tomb-shadowed records on the final path.

In an isolated ext4 fixture, stop a child process abruptly both
partway through legacy unlinks and just after a subsequent group
sync. Prove all old/new records and signed bytes on independent
reopen, then resume to the identical completed groups. This is
process-death recovery, not forced drive power loss or validated
ENOSPC admission. Require normal/race, grouping failure controls,
producer and both Linux builds before promoting the patch.
