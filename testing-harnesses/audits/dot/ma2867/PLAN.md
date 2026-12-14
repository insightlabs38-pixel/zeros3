# MA2867 — Stress a dense descriptor count with sparse actual coverage

The clean locator gate prices work by the number of run descriptors,
which is not the same as the number of distinct physical packs. Use
4,096 native V2 files, but cover only 128 of them, each spread across
32 real persisted runs. It produces the same descriptor count as a
fully covered 4,096-pack inventory without the same physical coverage.
Compare stock versus the fence in this scope and against the same
128 covered packs held in one native run. All records must count
exactly once. Compare exact bound states and actual lookup winners.
