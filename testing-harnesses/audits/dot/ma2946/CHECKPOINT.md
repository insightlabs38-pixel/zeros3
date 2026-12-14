# MA2946 · Normal compatibility checkpoint

The same assembled source passed normal real ext4 checks:
108 signed reachability reads, 44 ordinary Copy/Restore reads,
24 three-level-delta Copy/Restore reads during independent
publication, 72 raw/blocked Repack reads, and 60 strict CRC-only
reclaim reads. Total: 308. The group and pack outputs remained
exact on their controlled fixtures. Race and Linux builds are
separate gates; this is not publication approval for the patch.
