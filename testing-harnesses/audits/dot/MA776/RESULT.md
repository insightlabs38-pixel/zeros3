# MA776: Interleaved CRC and SHA bands — HOLD

Same framed CRC/SHA on exact MA767 base. Tested 16 KiB, 64 KiB, 256 KiB and 64,512-byte amd64 CRC-aligned bands versus two bulk passes for both arbitrary byte-kernels and ordinary/wide native snapshot reads. Digest matched the canonical frame SHA and all accepted native descriptors matched exactly.

At 2 MiB, the isolated 64 KiB kernel reached 0.916 CPU; at 16 MiB the same arm was 1.043 and at 32 MiB it was 0.966. The best large native ratios were 0.983 (ordinary, 276 KiB JSON) and 0.958 (wide, about 2.27 MB JSON), from different band choices. Neither reached the 8% full-path gate. Legacy and small controls do not run the band path. Keep bulk hashing, and do not frame the isolated 2 MiB result as a general win.

First attempt was an unused harness import and yielded no timings. The completed retry is the only matrix. See [LR372](../LR372/RESULT.md) for the hardware/backend distinction.
