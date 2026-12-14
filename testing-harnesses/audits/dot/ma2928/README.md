# MA2928 · Qualified proportional legacy regroup on DF91

The clean path does no membership allocation when there are no
loose records, probes only listed digests for sparse legacy input,
and builds one deciding map for dense input. Existing refresh,
authoritative tombs, shard validation, group append and fsync order
stay unchanged.

[MA2924](../ma2924/README.md) measured 3.94 MB→920 bytes on
grouped-only maintenance, 90% less allocation on sparse mixed
regroup, and 19% less in the dense cohort. This is the authority
group component used by Repack, not whole-command speed. The clean
patch reproduced all three ext4 group trees and reports, including
72 signed checks per normal/race run and explicit no resurrection
of a loose file shadowed by a tomb. All nine focused normal and
race groups and both Linux targets passed.

The full patch includes MA2909 on original DF91; the incremental
patch targets exact MA2909. Replay with `bash ma2928/run.sh`.
