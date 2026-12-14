# MA3015 · Seal sparse-only delta shared-list omission

The MA3012 guard preserved 1.75 MB per sparse/unchanged export
and kept the dense branch unchanged. Strip test toggles, keep
the existing base/target digest comparisons, retain the shared
list for import, and preserve exact wire data. Verify the
threshold, portable changes-only import/restore, the packed
lifecycle and integrity tests, race detector, both Linux
architectures and exact reapply. Keep this patch independent of
the larger export planner until both have separate receipts.
