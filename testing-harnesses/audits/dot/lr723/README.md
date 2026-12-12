# LR723: offload scheduling is not block-tier mirroring or block-device discard

## Read
- [MOST, FAST '26](https://research.cs.wisc.edu/adsl/Publications/most-fast26.pdf), §3 and Algorithm 1: mirror a bounded hot subset, choose the read tier using observed latency, and pace migration. Their two local storage devices and second physical copy differ from a ZeroS3 verified stub plus immutable remote object.
- [DisCoGC, FAST '26](https://www.usenix.org/system/files/fast26-bian.pdf), §§4, 5.2–5.4: use discard for eligible dead ranges and compaction for residual space. The reported production result distinguishes 32% less logical and 25% less total write amplification; it is not an S3 reimbursement rate or a measure of pack reclamation.

## Use, do not port blindly
1. Keep scheduling and semantics separate. MA2351 keeps exact cohorts and order; MA2354 tests whether deciding which metadata pack stays local can avoid building an unused exact usage report, while running the same full reachability validation.
2. Separate lower-tier congestion from parser work in future cold/warm shift trials: log disk/cache/HTTP read results, remote GETs and bytes, plus tail latency across arrival phases. On a single store, compare existing verified local cache versus fetching, not durability copies or new store-wide tier defaults.
3. A ZeroS3 sparse stub already frees appropriate local blocks when offloading. An immutable remote bundle cannot reclaim a dead subrange via local discard. Evaluate actual remote objects surviving retention expiry, rewrite bytes and physical local allocation independently. No format, replica or GC policy selected from the papers.
