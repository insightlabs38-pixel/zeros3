# MA2955 · Test exact two-pass bounded legacy regroup

MA2954 measures a retained live heap scaling with serialized legacy
frames. Compare a maintenance-only two-pass iterator against MA2951.
Pass one validates every file and retains only its exact content hash
and object ID. The second pass verifies byte identity before emitting
each frame; hold at most one pending frame and one group write buffer.
Preserve the same group cuts, validated fsync-before-unlink, and final
directory sync. The normal writer path is not changed.

Measure both sampled retained Go heap and uninstrumented native
elapsed time over real many-piece ext4 fixtures. Require identical
group bytes, signed contents, and interrupted migration recovery.
Reject a default two-pass route for small records or if reopen cost
outweighs the measured memory need. This is an experimental audit
patch, not an app format change or a power-loss claim.
