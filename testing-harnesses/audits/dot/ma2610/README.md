# MA2610: use one digest-position array for Verify grouping and replay

The final DF88 proof planner makes a whole-table int32 owner
array for union-find and a separate identically sized array for
plan scratch. The groups only retain member ordinals, not the
owners. Reuse one array and reset explicitly before replay.
Test exact ordered groups and sentinel reset under dense/sparse
populations at three table sizes. Report planner allocator
traffic, not measured RSS or whole-Verify speed.

All 45 arms returned identical ordered groups and restored
every scratch sentinel. At 1,048,576 digest positions, two
arrays allocated 8.42 MB versus 4.22 MB; at 4,194,304 positions
33.58 MB versus 16.81 MB. The per-table depth is unchanged;
only the duplicate allocation/initialization is removed. A
native whole-Verify test will measure process effects separately.
