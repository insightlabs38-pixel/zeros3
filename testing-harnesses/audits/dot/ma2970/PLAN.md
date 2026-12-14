# MA2970 · A file vanishing during exact stats must not truncate the walk

On the integrated DF92/93 source, walkFileBytes treats missing
walk entries as benign, but a later DirEntry.Info failure leaves
its callback early with ENOENT. The outer error filter then
returns the partial totals as a successful scan. Test a real
temporary file disappearing after readdir and before Info,
with an earlier and a later file in the traversal. Do not change
physical accounting, stable totals, permission/I/O error
propagation, or the meaning of a same-pass observation.

Exercise the production chunk, manifest and generic byte scans in
native ext4. Require the candidate to count the later files,
classify reachability exactly, and retain missing-root behavior.
Use a test-only hook for deterministic scheduling; any clean
patch must strip it and pass separately. This is concurrent
maintenance accounting, not a change to verification guarantees.
