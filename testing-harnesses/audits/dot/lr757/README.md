# LR757: test exact parallel Gear candidates without switching CDC

[ParaSync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf)
motivates separating boundary and checksum work and parallelizing
within large files. ZeroS3 already rolls only the final 16 bits
that any cut mask observes. Before its earliest eligible cut,
it has consumed all 16 necessary bytes, so a stripe can begin with
a 16-byte overlap and list potential absolute cut positions.
A serial pass then applies the existing minimum, target/max and
strict/loose masks. No protocol, constants, or boundaries change.

Compare duplicate stock with 1/2/4 workers and require exact
boundary lists and separate chunk SHA digest on real decompressed
CMake and curl releases, short lengths and stripe crossings.
Throttle per-stripe candidate accumulation and use exact stock
fallback on dense input. This is preloaded bytes and does not
qualify streaming memory or physical I/O. Only a reproducible
win warrants a bounded streaming/native integration.

All 45 archive arms and edge/dense fallback checks passed. Median
boundary-only milliseconds (stock A/A, 1 / 2 / 4 workers):
CMake 4.2.3 31.00/31.34, 48.64/24.95/13.63;
CMake 4.3.6 32.13/32.13, 52.52/28.73/15.02;
curl 8.24.0 9.98/10.10, 15.49/8.60/4.48.
Four workers cut preloaded boundary-search wall time 53–56%, but
allocated about 6–8 times as many bytes (only 31–98 KiB per archive).
One worker lost on all three, so this is not algorithmic work
reduction. Hashing and file I/O were untimed; no shipping claim.
