# MA2921 · Bounded reopen scratch native normal checkpoint

The one-parser clean increment passed normal tests on both actual
24,000-pin ext4 geometries (default 1 MiB and small 64 KiB groups).
Each reproduced the exact physical tree and 144 exact signed
ranges. Existing frame scan, group fault/lifecycle and producer
controls passed normally too. First attempt was compile-only;
the fixture variable is corrected. Race and Linux architecture
checks remain underway, so the clean patch is not released yet.
