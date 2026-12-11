# MA1497: combined cold-preset and block-read allocation handoff

One patch for DF71/72 engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`:
- [MA1472](../MA1472/RESULT.md) bounds temporary scratch reuse for the full cold preset pack-index proof.
- [MA1487](../MA1487/RESULT.md) removes the 32-byte diagnostic escape on a dictionary cache hit.
- [MA1489](../MA1489/RESULT.md) avoids the three block-table allocations for short tables in verified packed reads.

Each source change is unchanged from its standalone candidate. A single new whole-source seal supersedes the three individual seals; producer keys did not change. Apply the bundle instead of stacking the three standalone patches. It makes no format, cache policy, or compatibility change and does not remove verification.

On the integrated source, the focused execution and race lanes each exercised 410 signed byte-checked requests across both cold-preset cases and restartable DEFLATE/LZRC ranges, plus an independent remote-span test and producer identity. Both Linux architectures built. Zero-fuzz application reproduced the source and the three mechanical test adaptations. Performance numbers remain the separately isolated measurements, not a combined throughput claim.

Patch: [pack-read-allocation-bundle-df7172.patch](pack-read-allocation-bundle-df7172.patch).
