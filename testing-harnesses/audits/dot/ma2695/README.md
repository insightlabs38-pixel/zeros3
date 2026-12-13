# MA2695: qualified typed cold namespace projection

Apply to sealed MA2682 source `f49307ea8eff969b10a2042093dfc12e7f6a265d`.
Result `4e6eadca4ee26da3bcfb4db32ded0bfef61ebbe4`. The new cold path
captures typed UUID/digest inputs; borrows bounded pack handles; reads
verified binary identity metadata without building chunk reference
strings; and uses bounded digest-message scratch. Loose and legacy
formats remain supported. Source stamp/map regenerated; producer
closure sums and wire encoding are unchanged.

| Actual stored CMake lane | Old construction with scratch | Full candidate |
|---|---:|---:|
| 144 sparse files | 1.11 ms / 478 KB | 0.77 ms / 375 KB |
| 1,401 sparse mixed | 12.00 ms / 4.62 MB | 6.88 ms / 3.67 MB |
| 4,251 dense mixed | 27.91 ms / 13.95 MB | 21.08 ms / 11.48 MB |

This comparison's control shares the digest scratch code. MA2689 measured
all three changes against unmodified construction. Neither benchmark
claims a general sync, remote, or device latency speedup. Exact leaves,
guards and roots; six focused and race checks apiece; independent dense
and pre-projection peer executables; both Linux builds.
