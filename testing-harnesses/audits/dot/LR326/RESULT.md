# LR326: a bounded middle exists, but only on changed curl

7,320 exact native-LZRC route checks from 610 native non-delta roots, six fixed screen layouts and two repeats. The two broad corpora again lost to native root payload at every cap; no global conclusion based on raw source redundancy.

- Changed curl native root payload: 352,909 B (130 roots, ten native deltas excluded).
- Best screened moderate bound is a maximum eight-root cluster and 64 KiB ceiling: 325,171 charged modeled bytes, **7.9% below native root payload**, with 56,280 B maximum decoded dependency. Worst modeled cold whole-file transfer is 21,936 B vs 21,625 B for the same independent-LZRC roots, not versus native range reads.
- Group4x32/64: 340,758/338,553 B under native, weaker useful points. Group8x32: 347,617 B. Global256 is 341,334 B but has 81,473 B worst modeled cold payload; global128 lost to native.
- The cluster64 path charges 123,670 B shared; 120,241 B is still pinned after the deterministic one-third-deletion shadow. This weakens the apparent compactness and demands real live-cover rewrite/GC costing before any production design. It is a lab screen, not an independently frozen confirmation or a native engine/physical store saving.

**Promising scoped target, hold integration.** Test a separately acquired related-files holdout and compare actual platform allocation and native range latency. [LR327](../LR327/PLAN.md) first checks whether the large global component's apparent cold penalty is intrinsic or just an artifact of storing it as one object.
