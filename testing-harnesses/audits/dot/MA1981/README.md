# MA1981 — sparse-aware backup verification probe

Valid source-derived files on actual ext4. The stock verifier and a
prototype returned identical inventory callbacks and logical SHA-256.
Each lane ran four rotated pairs, with warmed filesystem cache.

| Three-file lane | App-level file bytes read, stock → candidate | Process CPU median |
| --- | ---: | ---: |
| Sparse | 75,501,336 → 73,728 | 51.58 → 43.72 ms |
| All holes | 75,501,336 → 0 | 48.55 → 42.97 ms |
| Dense | 12,585,798 unchanged | 8.48 → 8.51 ms |
| Small | 5,814 unchanged | ~0.05 ms both |

These are bytes delivered to the Go verifier, not device traffic.
Every logical zero is still passed to SHA-256. On Linux, SEEK_DATA
and SEEK_HOLE are advisory; filesystems may choose to report no holes
([Linux lseek manual](https://man7.org/linux/man-pages/man2/lseek.2.html)).
Not a patch recommendation: extent observations change what the
verifier observes if a file is modified concurrently, and this
prototype does not preserve the original extra-byte EOF read.
The separate exact-buffer-reuse experiment preserves sequential
read and EOF behavior.
