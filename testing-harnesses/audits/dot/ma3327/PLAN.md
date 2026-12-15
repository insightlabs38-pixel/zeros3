# MA3327: Stream a captured namespace for history-prune planning

The incumbent first materializes every decoded history list by
key, sorts the keys already emitted lexically by the namespace
view, then filters. Retain only selected rows while iterating the
same immutable generation and overlays; reserve the output once.
Do not keep any in-progress counts if a decode or iteration error
makes the scan fail. Keep the existing point path and comparator.

Price no selected rows, sparse selection, dense, single key,
missing bucket and cutoff on a real checkpoint with later
overwrites. Compare the entire ordered result byte-for-byte
including internal sequence/digest fields. Interleave a real
write after capture and verify the old and next plans both
reflect their own valid views. No publication or policy change.
