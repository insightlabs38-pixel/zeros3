# MA1651: local cache-control replay of transaction windows

DF77/78 and the [MA1648](../MA1648/RESULT.md) reader trial.
Read only verified unit ranges from legitimate scratch segments.
Interleave stock versus the 512 B record cap, either with an
already read file or after a file-scoped cache-discard advisory.
No system-wide cache changes and no durability or proof changes.

The process block-read counter stayed at zero in all 84 cases,
so this does **not** establish cold-device performance. Linux
documents [DONTNEED as advisory](https://www.man7.org/linux/man-pages/man2/posix_fadvise.2.html).
All authenticated units matched and signed reopen controls passed.

Warm direct unit-reader time fell from 3.33 to 2.34 ms in dense,
0.44 to 0.28 ms in mixed, and 0.17 to 0.12 ms in wide. Bytes
returned stayed 48–59% higher. These short measurements exclude
the earlier structural scan, which normally warms these bytes.
Do not promote a default on the basis of an unverified cold
control; keep syscall savings separate from device traffic.
