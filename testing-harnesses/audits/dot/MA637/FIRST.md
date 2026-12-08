# MA637: preserve eager disabled-cache behavior

Exact MA635 candidate narrowed by one guard. The retained disabled-cache branch is explicitly tested, including the initial pack snapshot; the active cache initial snapshot test, paired exact signed/native check, native run read/fallback and root producer guard passed (14 focused). Pending the narrower guard's own race/vet/stand-alone and real corpus checks; the original MA635 received these separately.

Disabled-cache control median ns (old, MA635 unconditional, MA637 guard):
- CPU 0: 66923, 67543, 66408.
- CPU 8: 64838, 65555, 65245.
All medians allocated 616 B and 12 objects. The earlier larger CPU0 loss did not repeat. Narrowed guard instead makes the proof explicit: without a cache no read can benefit by skipping construction; before a final chunk cached readers still preserve subsequent snapshot behavior.

Warm signed handler in both reorders retained 5056 → 4848 B and 86 → 81 allocations, and warm native 400 → 240 B and 4 → 1. Handler medians MA632/MA637 were 10247/9436 ns and 9686/9630 ns; as before scope is local handler/recorder, no general signed latency claim. Candidate publication intended only after exact guarded full qualification.
