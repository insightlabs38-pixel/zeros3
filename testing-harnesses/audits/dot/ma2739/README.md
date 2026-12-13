# MA2739: exercise a real staging-limit backoff at 96 KiB

Repeat MA2737 at a tighter 96 KiB hard staging cap with the same
raw/DEFLATE source builds and 64 retained objects. The unbounded
pass deferred all three attempts in both stores without changing
the source files. Two-source passes again retired all 31 packs in
17 passes including the final empty pass, with at most 63,806 B
written in any pass and 16 final packs.

The compressed-source input-byte lane actually backed off:
128 KiB input hit one atomic stage deferral; 64 KiB input then
converged in 15 total attempts, with peak successful staging
85,372 B and 13 final packs. Raw-source 128 KiB did not need
backoff and took 31 passes with 30 final packs. All outputs
reopened and deep-verified exactly, and no pack temporaries
survived. Existing controls are enough on these fixtures. This
is not a guarantee that every individual source fits every cap.
