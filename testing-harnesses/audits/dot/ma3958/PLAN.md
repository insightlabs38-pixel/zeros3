# MA3958: real-disk factorial for both verifier memory changes
Only after independently qualified MA3948 and MA3952. Create four
real ext4 metadata checkpoint archives through ordinary store
operations (80/1,536 rows, short high-entropy/hierarchical). Compare
stock, archive-frame reuse, owned decoded-key single allocation,
and both on unchanged bytes/digest passes/checkpoint comparisons.
Report allocation bytes and calls plus paired warm elapsed and
first scan read coverage. Distinguish compositional results from
adding independent isolated estimates, never infer cold-device IOPS.
