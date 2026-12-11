# MA1445: keep the same COVER hash with a sparse scratch table

A bounded open-address table stores only buckets present in up to 128 KiB of training data. It preserves stock hash collisions, zero-frequency contributions, scan order and choices. Twenty native panel/cap pairs produced byte-identical dictionaries; 192 KiB inputs take the unchanged stock fallback. Training frequency and sliding counts are still exact for the original hash buckets.

For the 96 KiB dictionary target, median training time fell **31–84%** on the eight measured panels, with **86–99% less allocation**. At the 16 KiB target, allocation still fell 48–96%, but both 96 KiB and both 128 KiB input panels slowed down (5–43%). These are training microbenchmarks, not claims about how often stock staging supplies short training data when requesting a large cold dictionary. A blanket sparse default is rejected. The experiment is retained for profiling the sparse cold case separately from the dense table change.
