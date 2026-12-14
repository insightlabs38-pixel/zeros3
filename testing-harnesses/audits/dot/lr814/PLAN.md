# LR814 — Physical upper bound for reclaiming dead group ranges without copying

[DisCoGC (FAST 2026)](https://www.usenix.org/conference/fast26/presentation/bian)
combines discard and compaction for append-only storage. ZeroS3's current
sealed group index and fallback frame scanner do not encode intentional
holes, so this experiment must not create a live group file. Use a
shadow ext4 copy with deliberately invalid native magic, protect header,
seal, and every kept frame, then punch only whole eligible 4 KiB pages.

Measure allocated blocks actually released at 25/50/90% simulated dead
frames under both scattered and contiguous expiry. Verify actual native
survivor bytes at their original offsets. This is an upper bound, not a
safe production format or a substitute for compaction/recovery proof.
