# LR743: synchronization pipeline granularity, after DF86

Primary sources read: Zhang et al., [ParaSync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf), §§3–5; Zhang et al.,
[SkySync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao.pdf), §§3–5.
ParaSync decouples phases inside one file, including matching and offset-based
reconstruction. In contrast, ZeroS3's DF86 already overlaps whole windows.
A relevant question is whether an additional mechanism is needed to remove
stalls, or whether the current window size captures the benefit. SkySync reuses
compatible storage-layer checksum metadata; independently finalized block
hashes do not compose to the established ZeroS3 SHA-256 digest. Do not change
CDC, signed wire identity, or trust model here. MA2511/12 test narrower forms
of reuse which do not transfer either paper's protocol.

Hold exact DF86/87 preview code constant. Two pinned source-release trees,
real signed clients and servers, and widths of 32, 128 and 512 compared in
forward and reverse order. Per-operation delay is 0 or 7 ms inside selected
handlers, not a simulated WAN link or a storage durability measurement.
Restored bytes and logical accounting must match; request counts and upload bodies are measured
but do not include TLS/HTTP framing. No new default proposed from two samples.

Result: all 24 lanes restored exact bytes and reported identical logical
accounting. At 7 ms per selected handler, width 512 completed in 104–114 ms
across both corpora, versus 147–337 ms at width 128 and 350–723 ms at width
32. Each endpoint operation went from 18 to five to two calls. Without
added delay 128 and 512 broadly overlapped; one run was a clear host
outlier. Wider windows also removed 320 bytes of native upload framing
without changing payload. Treat this as evidence for preserving the larger
existing window allowance, not for increasing the current 1,000-object cap
or redesigning the wire pipeline.
