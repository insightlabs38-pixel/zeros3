# MA9: journal replay and namespace page lookup

**ACTIVE.** Source 15992–17961 read on Q1 pin 133703d6. Five isolated ideas and exact patches persisted before benchmarking: cap the short replay buffer, borrow resident payloads only for the existing non-retaining path, use a fast standard page-key comparator, stack short validation scratch, and scope process-wide GOGC across overlapping store opens. The last is a correctness test of process state; it is not a latency or memory claim. Baseline, candidate and affected engine tests plus A/B timings are underway. Nothing has been promoted.

The new overlap regression test failed as expected on the unmodified baseline: with caller GOGC 123, two replaying opens begin at 400, the first exit restores 123 while the second is still replaying, and the final exit leaves the process at 400. This is a process-level setting leak on benign concurrent opens, not a store damage claim. The isolated bracket patch is still under validation.
