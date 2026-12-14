# MA3049 · Qualified same-open snapshot identity

[Standalone patch](sealed-df94-snapshot-single-open.patch) against
DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Read snapshot
descriptor bytes and its file identity from the same open handle,
without a second path lookup on success. Preserve legacy path errors
when the open fails, and keep the existing decode/bounds, page checks,
and session invalidation. This does not change the index layout.

15 focused and 15 race groups passed, including inode replacement,
five byte bounds, three path errors, signed lifecycle and portable
restore. Exact reapply, unchanged producer closures and both Linux
builds passed. Timing was inconclusive; publish as a correctness and
I/O simplification independently of MA3046, not as a speed claim.
