# LR454: stage-local I/O overlap and foreground protection

Three FAST '26 papers lead to two independently testable changes, not one combined patch.

## Move work earlier only when its inputs are known
[Hao et al., AITURBO](https://www.usenix.org/system/files/fast26-hao.pdf) use known transfer plans to overlap forwarding to storage. This has different hardware and data paths from ZeroS3; the useful comparison is when a unit is ready to dispatch, not their reported performance. In ZeroS3 the part digest, part geometry and upload identifier are sufficient once the key is known. A bundle whose object name requires a whole-source digest is not in this group. MA1237 compares precompute-all with streaming release of signed parts at the same cap. Require exact ordered completion, exact full readback and unchanged source/declared request bytes.

## Evaluate background resource changes by foreground service, too
[Ren et al., HATS](https://www.usenix.org/system/files/fast26-ren.pdf) show that spreading work is insufficient to characterize the tail cost of background jobs in Cassandra, and adapt compaction scheduling separately. [Baron et al., ACOS](https://www.usenix.org/system/files/fast26-baron-updated.pdf) provide a production counterexample to a one-class assumption: some traffic uses a non-latency-sensitive endpoint. Neither recommends a direct port to a single-store semaphore. MA1238 tests whether sizing and charging clipped scan windows changes narrow-read tails while competing for the same actual limit, including a delay control. Only design a bounded foreground reserve if mixed service shows a repeatable cost with a useful scan benefit; include foreground-only and background-only controls to price unused reserve.
