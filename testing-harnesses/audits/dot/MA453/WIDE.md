# MA453: restricting verified clipping to large frames is still a tradeoff

Freeze the clip to coded frames at least 64 KiB and requests at most 4 KiB. The same selected inner-only baseline and exact original Lua, nginx and zlib archives are used, with two reversed native process orders. The zlib proof test exercises an actual 82,733-byte coded frame with a small clipped range. A mismatched expected frame hash still returns no bytes.

The guard drops nearly all memory impact on Lua and nginx (less than 1% either way). It retains the zlib savings: warm −29–34% allocation; process-cache-cold −22–23%. The zlib warm 32 KiB basis p50 was still slower in both matched run orders, about +52% and +12%, while its cold median was ~11% faster in both. The application result is a real allocation/CPU tradeoff, not a generally faster implementation.

Do not select either variant for the default audit stack. The sustained allocation win makes the patch useful for future memory-constrained or cold-focused A/B, without relaxing verification. Do not tune a second threshold to this three-family result. A separate authentic family or a different ownership/hash design is the next gate.

Reproduce on the exact DF49+MA451 source with this diff alone, the included wide proof test, and LR234/LR236 original inputs and harnesses. Run stock and guarded patch in reverse orders, with all exact outputs and digests checked. See [the broader clip study](README.md).
