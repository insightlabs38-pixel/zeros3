# MA3842: stop the checked Concat eligibility walk at its right edge
Four ordinary and four race witnesses preserved exact Concat eligibility
and native replay for 32 and 32,768 references, with both fully stored
and mixed layouts. A derived member outside the requested range is not
consulted, while one intersected by the request retains the original
rejection. Zero-length and whole geometry are covered.

For 32,768 stored references, the early-clip isolated eligibility
median was 41.63 µs versus 6.26 ns per call in repeated in-process batches;
32 references were 31.25 versus 5.76 ns. Middle was 39.18→20.51 µs and
late 41.25→40.85 µs for the wide case. These are branch-only controls,
not request timings. Wide whole was effectively flat (41.69→42.01 µs).
Linear cost remains elsewhere in native reconstruction; no signed claim.
The original branch remains gated on fully validated member geometry.
