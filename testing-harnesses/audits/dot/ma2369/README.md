# MA2369: verify the sidecar admission trade-off with real dictionary bytes

Use authentic verified native sidecar bytes from a real LZRC stub, aliased to different test paths to isolate ordered cache behavior. Compare admitting or only using each first dictionary sidecar under tight pressure, an all-fit control, and a return to recently dictionary-touched sidecars. Every dictionary entry must match. Aliases share the filesystem inode and do not model cold-device latency or signed overall throughput. Synthetic classification is supplied explicitly by the harness. Pending native results.

## Result

On the 40,644,096-byte cap (384 aliases at the actual 105,844-byte charged sidecar size), both policies verified 768 cold dictionary-sidecar lookups. When returning to 192 earlier short-read paths, default admission reparsed all 192 and bypass reparsed none. When 192 of the latest whole-read paths instead became short reads, the result reversed: default reparsed none and bypass reparsed all 192. The all-fit return tied at zero despite bypass retaining much less metadata. This proves a real verified-directory pressure tradeoff, not a default policy recommendation. MA2372 exercises the same decision under signed traffic on two separate actual stores, not aliased paths.
