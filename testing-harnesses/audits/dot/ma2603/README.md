# MA2603: slim completed authority lookahead on final DF88

Rebase the independently qualified MA2595 replica plan reuse onto
the final DF88 authority pipeline. Its completed-object history
only needs successful digest sets to decide when to renegotiate;
retain just those descriptor slices, not the entire completed
object, staging bytes, metadata, offsets, or negotiation maps.
Do not change parallelism, expiration, commit order, or the
conditions that mark a plan stale. Exercise all three owner
authority-pipeline checks, ordinary signed, dry-run and races.

Final DF88 needed its factored renegotiation accounting adapted
to the two descriptor views. All 90 isolated plan arms matched
exactly, with 8,192 all-distinct references allocating 0.86 vs
1.85 MB and 40 distinct among 8,192 allocating 14.6 KB vs 1.14 MB.
The ordered authority-pipeline, legacy destination, ordinary
duplicate references, and concurrent conflicting-write checks
passed. The archive-ready ring no longer retains closures;
that lifetime property is from code, not a measured process
memory improvement. Focus and race receipt groups are included.
