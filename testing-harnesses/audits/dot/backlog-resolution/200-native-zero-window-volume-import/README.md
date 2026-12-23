# 200: skip dirty buffers for aligned explicit-zero import windows

**Accepted independent native patch.** DF140 sparse-volume import path, exact latest owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, base engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, candidate/replay 00864590d32cd596e1457a6413e1fe728bb1f38a.

Import already reads bounded 1 MiB source windows and classifies staged all-zero blocks as explicit zero. A fully aligned all-zero window (including the final logical tail) can use the existing WriteZeroes operation directly instead of accumulating dirty block copies, sorting, checking and merging them later. Existing sparse-file data-region enumeration, unaligned edge handling, short-stream rejection, generation publication and storage format remain unchanged. The byte scan is exact; holes remain holes and explicit zeros remain allocated logical extents.

Actual native 24 MiB +137 byte fixtures with 4/64/256 KiB block sizes and zero-only, mixed real CLDR source + zeros, dense real source, and actual sparse regular files with explicit allocated zero extents and partial tail. Two interleaved complete stock/candidate runs each (48 lanes) and three repeated confirmation pairs at 4/64 KiB (48 lanes). Each verifies exact independent SHA of logical volume, exact data/zero/hole extent list, reopened deep store proof, and short-input refusal without new root. Initial host timing outliers on both sides; confirmation below reports medians without ignoring original logs.

| Block | Workload | Stock ms | Candidate ms | Stock allocated MB | Candidate allocated MB |
|---:|---|---:|---:|---:|---:|
| 4 KiB | zero | 70.84 | 5.11 | 28.20 | 1.15 |
| 4 KiB | mixed | 130.86 | 54.68 | 34.03 | 15.69 |
| 4 KiB | dense | 99.32 | 89.13 | 42.72 | 40.56 |
| 4 KiB | sparse | 5.15 | 5.76 | 7.30 | 6.22 |
| 64 KiB | zero | 7.44 | 4.26 | 26.96 | 1.14 |
| 64 KiB | mixed | 13.69 | 13.82 | 28.10 | 12.33 |
| 64 KiB | dense | 35.17 | 30.00 | 29.83 | 27.67 |
| 64 KiB | sparse | 4.90 | 3.44 | 6.53 | 5.48 |

Initial 256KiB zero alloc 27.10→1.14MB; mixed 28.57→12.57MB; dense/sparse wall near parity. Main robust benefit is 95.8–96.0% allocation reduction for zero input, 54–56% mixed; wall fluctuates and no universal latency claim. 4KiB sparse confirm one 12.4ms candidate outlier; other candidate runs 4.8/5.8ms, stock 4.9/5.1/6.4ms. No concern in exact correctness.

Producer identity and source map pass. Focused race test 4KiB zero/mixed/sparse passes, all exact digest/extent/deep and short-stream controls. Exact patch byte replay. Standalone test doesn't establish strict retire-all or full suite. Reproduce with retained test and real CLDR corpus under ZEROS3_LZRC131_ROOT, ordinary TestBacklogVolume200Import and -race selected 4KiB cases. First candidate-only test logs and failed stock command from earlier combined fixture compile are retained as .first and excluded from paired results.
