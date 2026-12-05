# ZeroS3 Dot research state

- Status: LR26 complete. Run token 8fad208e01c4093ef9d2f28a retains the campaign lease below.
- Tested baseline: DF38 7a97e801e273c9a56317590a25b14cfd5549bb70. Read-only upstream observation: DF39 still active at f0ac703c5f29a8e0f8caa2f60c9010a1981bf1a4.
- Last completed: LR26 separate initial locator build grouping and runtime cap. Larger grouped build wrote 8.64 MB instead of 26.07 MB and sampled RSS rise 9.97 MB instead of 28.23 MB on 131,072-primary inventory, then rebound under the 512-record setting with zero new writes. Matched controls, 750 signed reads, fresh churn and cache profiles, six full primary papers. No default or new engine code.
- Previous: MA36 59f86e29 row ownership/buffer cap; LR25 1c4109f6 verified prefix membership.
- Next: MA37 isolate the initial-build grouping coupling; prototype bounded larger initial grouping, measure heap/disk/cold/reopen and no change to steady-state spill admission, compare conservative bounded fallback. Preserve reviewed alternatives and native test code.
- Heartbeat: 2026-12-05T00:57:26Z. Lease until: 2026-12-05T01:42:26Z.
