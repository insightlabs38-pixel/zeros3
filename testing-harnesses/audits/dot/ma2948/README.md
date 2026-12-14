# MA2948 · Qualified incremental legacy retirement

Regroup keeps the original full upfront validation and frame list.
After each replacement batch is written, synced, and indexed,
unlink only its equivalent legacy files. Keep tomb-shadowed stale
files on the final path and sync all touched shard directories once.
No change to group boundaries, seal encoding, record bytes or
format. This changes co-residency, not peak heap.

The exact MA2931-based candidate passed two actual abrupt child
exits: before a legacy unlink with 705 legacy files remaining, and
after a subsequent group sync with 457 remaining. In each case a
fresh store recovered every record, served exact signed ranges,
then converged to the same completed group files. Eight normal
and eight race groups passed, with signed96 in each and both Linux
build targets.

[MA2945](../ma2945/README.md) measured wide temporary authority
blocks 6.64→1.00 MiB, exact final bytes, unchanged group and
directory sync counts and paired elapsed near parity. Test results
do not claim power-loss or disk-full behavior. Follow the same
offline migration and legacy-writer exclusion requirements.
Replay: `bash ma2948/run.sh`.
