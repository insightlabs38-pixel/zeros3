# MA1047: isolate the uniform fast path before the normal scanner

On MA1038, retain uniform-only as a candidate for clean qualification (MA1050). Both variants preserved full table, bases, accepted anchors and read counters in 324 comparisons. No modified sampler or table policy.

- Wholly constant chunks at 32 MiB: selected uniform 272→21 MB and ~264–380→4 ms; all-zero unsampled control 37→4 ms with unchanged allocation. Fast path verifies every byte after cheap probes and keeps precisely the first useful attempts.
- Ordinary random control ~64→66 ms for uniform-only and real TAR close to the later A/A. Comparable operations underpin the default-path decision, unlike MA1044's normal-loop threshold.
- Optional repetitive hint made almost-uniform inputs allocate ~21 MB rather than 272 MB, but ordinary random slowed about 15% in this screen. Preserve separately; don't bundle it with the clean uniform shortcut.
