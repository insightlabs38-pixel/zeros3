# MA2978 · Classify exact canonical chunk paths without rebuilding two strings

Integrated DF92 uses a real directory path and generates the
canonical path from the decoded digest to check equality. In
its normal two-level shard loop the parent names are already
known. A valid lowercase digest is canonical exactly when its
first two pairs equal those parents, provided the store uses
the same cleaned chunk root. Compare this spelling directly,
construct paths for odd entries and nested directories, and
fall back to the original equality for a different chunk root.
No metadata call, digest validation, odd-path handling, or
deletion check is removed.

Measure whole native loose discovery on the same ext4 inputs:
quiet and reclaim rotations, stock vs direct prefix vs A/A;
also run the real DF92 odd-path, external change, restart, and
concurrent publication oracles. The experiment is independent
of the compact inventory representation.
