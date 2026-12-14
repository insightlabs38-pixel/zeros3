# MA2883 — Smaller borrowed-run buffers reduce allocations; count the I/O

Qualified-style large-run buffered decode on native default-threshold
data, but still warm local test files. Compared full reopen with the
one MiB cap against smaller limits, changing no file format.

| Large-run cap | Allocated bytes vs 1 MiB | Section ReadAt calls |
|---|---:|---:|
| 1 MiB | 1.000× | 5 |
| 256 KiB | 0.902× | 14 |
| 64 KiB | 0.878× | 53 |
| 16 KiB | 0.872× | 206 |

The 256 KiB arm had about 5% less paired median wall and lower CPU
in five of seven. All 168 signed reads and pack bytes matched.
The lowest memory cap increased calls fortyfold. Do not lower the
sealed patch's defaults solely from this warm result; cold I/O
needs its own test.
