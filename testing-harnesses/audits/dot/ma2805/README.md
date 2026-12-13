# MA2805: pooled mmap row scratch removes the allocation, CPU is mixed

Keep the mapped fault guard, actual row copy, accelerated standard
CRC, position and pack checks. The reusable buffer is released only
after the validated record has copied all fields. Ordinary file
reads retain their original branch.

On 1,024 mapped rows from real archive packs, the exact descriptors
matched the file-backed reader and warm allocations fell
1,024→0. The archive and large native fixture batch/point runs
checked 4,718,592 paired batch requests, plus payload samples and
unchanged physical inputs. An eight-worker race test checked
32,768 actual mapped results against file-backed results.

Archive all-hit batch CPU was 0.776×, but large all-hit was 1.109×
and large mixed was 1.068× with all six runs slower. A globally
pooled per-row change does not earn adoption from that comparison.
Test per-batch scratch to amortize allocation without adding a pool
operation for every row. No format, digest or checking changes.
