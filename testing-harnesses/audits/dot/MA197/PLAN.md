# MA197: Short-bucket native locator search
Persisted locator lookups run a search on about 4–8 contiguous uint16
fingerprints per bucket. Compare binary search, early-stop linear, branchless
lower-bound count, and four-way accumulation over two deterministic SHA-256
seeds. Verify every lower bound and duplicate span. For native pack snapshots
force old records into a persisted run; compare single and batched lookups at
0, 2, 20, and 100% existing objects, including exact full digests and row reads.
Keep the production binary-search fallback above 12 fingerprints. No change
to disk format, bucket geometry, row admission, or full-digest proof.
