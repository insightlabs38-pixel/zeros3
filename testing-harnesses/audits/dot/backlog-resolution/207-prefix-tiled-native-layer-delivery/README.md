# 207: prefix-addressed native tiled layer delivery

**Held strong functional prototype using current native objects.** F44 selective cache layout follow-up from 206 and [ObjectCache (2026)](https://arxiv.org/html/2605.22850v1), which combines prefix-addressed chunk objects and layer-scheduled retrieval. Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d and engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Actual two 16MiB tensor-shaped scientific-data contexts (512 tokens ×16 layers ×8 heads ×256 bytes). Shared 384-token prefix (12MiB), distinct remaining **128 tokens / 4MiB**. These are real numerical array bytes in a reproducible tensor geometry, not trained-model attention or GPU benchmark. Store native whole token-major, whole layer-major, and 64-token layer-major chunk objects keyed by SHA-256 of actual exact chunk bytes. For tiled objects, only publish each unique chunk once. Reopen and verify exact requested rows for both contexts across every layer and repeated lane, plus deep store proof. All pass.

| Layout | First context allocated bytes | Both contexts allocated bytes | Incremental bytes |
|---|---:|---:|---:|
| whole token-major | 16,834,560 | 21,258,240 | 4,423,680 |
| whole layer-major | 16,830,464 | 23,605,248 | 6,774,784 |
| tiled layer-major | 16,850,944 | 21,057,536 | 4,206,592 |

Tiled layout preserves the six exact shared prefix object identities (8 first context, 10 unique after second). Whole token-major deduplicates much of the shared prefix through ordinary CDC but has poor layer-selective access geometry; whole layer-major has efficient layer ranges but lower prefix reuse in this input. The tiled approach saves about 2.57MB incremental allocation vs whole-layer and 0.217MB vs token-major, at only 16KB more first-context allocation than token-major.

Median local CPU/storage time across two contexts and three repetitions each for the full 384-token matched prefix:

| Read plan | Native range calls | First complete layer ms | Total ms |
|---|---:|---:|---:|
| token-major, layerwise | 6144 | 1.378 | 23.786 |
| token-major, whole prefix | 1 | 3.097 | 3.098 |
| layer-major, layerwise | 16 | 0.972 | 15.726 |
| tiled layer-major, layerwise | 96 | 0.443 | 5.284 |

All reads are byte-exact, requested logical bytes 12MiB for complete prefix. "First complete layer" measures local native read+verification, not model TTFT; whole prefix figures assume layer access can begin only after obtaining the whole requested prefix. Whole token-major full prefix gives lowest total latency on this local fixture, while tiled offers faster first-layer access and exact prefix keys. An engine-side ordered reader/consumer could gain from the existing native layout without a new persistent format. A production multi-object network interface would need separately specified authentication, authorization, resource budgets and model-consumer semantics, not covered here.

This is a concrete storage-side lead for LMCache-style chunking and layer pipelining ([LMCache §§4.1–4.2](https://arxiv.org/html/2510.09665v1)); no GPU or RDMA available. Preserve the fully reproducible local fixture and explore batched immutable range consumers and held-out real model KV measurements if suitable hardware becomes available.

Reproduce with exact owner engine and all included tests/helpers, ZEROS3_LZRC131_ROOT pointing to real arrays108/fixtures; run TestBacklogKV207Prefix. No engine format or server route changed.
