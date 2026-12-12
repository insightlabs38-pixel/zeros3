# LR609: Deep Verify raw reuse removes allocation, not backing reads

[DINGO (OSDI 2026)](https://www.usenix.org/system/files/osdi26-athlur.pdf)
motivates separating maintenance reuse from cache-resident work.
[Advancing Data Integrity in Linux (FAST 2026)](https://www.usenix.org/system/files/fast26-gupta.pdf)
treats end-to-end integrity as more than a device check. Neither argues
for dropping an application digest; both Verify passes remain independent.

Native DF79, private 17-pack raw fixture (16 data packs and one counted
metadata segment), 512 × 64 KiB referenced chunks. Three rotated pairs
with prewarmed files and three after file-specific DONTNEED advice on
ext4. Compare both private raw-read buffers enabled to the stock caller
behavior. All 12 full Verify reports and 36 signed ranges were exact.

| Setting | Allocation stock→borrowed | Linux process read_bytes |
|---|---:|---:|
| Warm | 80.08→4.87 MB | 0 bytes in every arm |
| After file-specific advice | 80.08→4.87 MB | 33,640,448 bytes in every arm |

Median CPU fell 95.2→74.9 ms warm and 105.5→88.1 ms after advice.
The allocation win holds with backing reads charged, but no charged I/O
was eliminated; Linux accounting is not a storage-device trace. The
advice applies only to the generated fixture files. Reproduce using
MA1857's generator, MA1826 source support and the adjacent test.
