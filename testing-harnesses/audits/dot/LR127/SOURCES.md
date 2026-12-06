# Sources and scope
- [ByteTier, FAST ’27 spring prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-huang.pdf), separates foreground performance-pool persistence from later aggregation and recoding to its capacity tier. LR127 charges the second copy explicitly rather than carrying the paper's throughput claims over to local files.
- [ACOS, FAST ’26](https://www.usenix.org/system/files/fast26-baron-updated.pdf), §3.2–3.3, writes to mutable replicated containers before an immutable seal and rewrites sealed containers during collection. Its replication/erasure-coding costs are unlike ZeroS3; the transferable distinction is append, seal, and later reclamation.
- [TapeOBS, FAST ’26](https://www.usenix.org/system/files/fast26-wang.pdf), Figure 5 and write scheduling, uses an asynchronous persistent buffer to align cohorts. LR127 enforces a finite four-lane stage and bounded ages instead of assuming an unpriced queue.
- [LR126](../LR126/README.md) defined the retention graph and hard cohort baseline. LR127 checks exact no-delay equivalence for every release, profile, cap, and threshold before scoring any new policy.

Physical totals include ingress, durable staging payloads, optional
recode writes, and ordinary GC writes. Native raw append can retain
dead records until later GC; a compressed replacement can drop them
after exact liveness. The optimistic lane assumes data is already
compressed before it reaches the stage, excludes encode CPU, and
does not assume that the production append path has this property.
