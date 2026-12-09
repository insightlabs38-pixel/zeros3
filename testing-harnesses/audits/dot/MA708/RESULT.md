# MA708: share one successful reserve release across concurrent retries

DF61 pinned source with MA707 orphan reclaim. Candidate records a process-local release count, advances it only after a successful removal while holding a dedicated mutex, and lets an ENOSPC request retry once if an overlapping request released the reserve. An old release cannot grant a later request a retry. This is separate from the qualified orphan patch and is not proposed as a merge-ready patch.

Two signed requests at the MA706 diagnostic barrier both received 204 and both keys were removed. A later request without a new release made one failed attempt; persistent ENOSPC after release made exactly two attempts and kept the object. Twelve additional repeats of each control passed using the same compiled binary. Existing MA705 signed single and batch cases passed twice in the initial run. Remaining work: race and clean producer guard, cross-form concurrency, and clear boundaries for cross-process behavior. This work uses injected journal faults on owned data, not a filled filesystem. 

New compile 46.018 s wall, focused initial tests 0.460 s, reusable binary controls 0.085 s in this sample. The cloud connection remained usable through both compile/run cycles and readback. Do not infer idle behavior or prior interruption causes.
