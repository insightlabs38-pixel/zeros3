# MA3007 · Verified export-planner gains transfer to delta export

All 108 timed exports had identical bytes and reports, from
the same reopened store in each lane, including 183 MB mixed
full images. All candidates retained manifest proof and writer
behavior. Paired medians against unmodified stock:

| Corpus | Full CPU / alloc | Changes-only CPU / alloc |
| --- | --- | --- |
| Shared official archives | 0.928 / 0.802 | 0.310 / 0.248 |
| Mixed releases + unique tails | 1.006 / 0.926 | 0.685 / 0.627 |
| Mostly unique | 0.874 / 0.709 | 0.540 / 0.511 |

The mixed full path did not get faster (A/A CPU 1.009×);
allocation improved in all six pairs. Shared and mostly unique
full had 5/6 and 6/6 lower CPU. Changes-only CPU improved in
5–6 pairs per lane, 31–69%. Mostly unique used the typed
reader but never selected the map. This measures end-to-end
CPU and allocation with a SHA sink, not disk/network throughput.
MA3010's mostly-unique guard passed; the clean patch still
must pass normal, race, restore and cross-build tests.
