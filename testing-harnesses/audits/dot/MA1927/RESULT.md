# MA1927: Fresh-process holdout confirms query allocation savings, not faster opens

Same native 40-run generation and 262,144-row catalog as MA1925,
but each of eight rotated pairs runs in a fresh Go process. Older
directories use the exact existing on-demand lookup path. Every child
checked all 40 posting answers, run digests and the same 32 retained
directories. No change to retained policy or stored layout.

Stock allocated 5.07 MB, the no-retain/sized variant 3.87 MB. Median
CPU was 42.91→42.14 ms and wall was 41.94→40.66 ms, with a stock
outlier and mixed within-pair timing. Treat this as ~24% less
cumulative query-open allocation, not a latency win or resident-memory
claim. Newest directories and every generation check are unchanged.
