# MA1559: reuse the remote disk-cache write frame

**Qualified standalone** on DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`,
engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`. Apply
`remote-disk-write-scratch-df7172.patch` with zero fuzz.

Reuse only a temporary WriteAt frame for 16 KiB pages and short
tails. Every byte sent to the file is overwritten with the current
page, marker and checksum. Cached read bytes, checksum, single
write, file format, space-floor and eviction behavior are unchanged.
The write buffer is not retained by a cached page. Larger pages
keep the original allocation.

[MA1556](../MA1556/RESULT.md) measured 18,520→88 allocated B/op
and ~7.7→3.0 µs median local write time at 16 KiB. The 32 KiB
allocation control is unchanged. This is neither retained heap
nor persistence/throughput on a real provider.

Normal and race both passed 128 concurrent valid disk
write/readback slot checks including tails and fallback width;
60 signed ranges per mode after offload/reopen; disk-cache restart,
deep verified seeding and raw remote spans. Six normal, five
race, unchanged producer digests and both Linux builds.
