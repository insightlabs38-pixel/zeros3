# LR95 primary sources

- [Fast ACS: Low-Latency File-Based Ordered Storage, USENIX ATC 2025](https://www.usenix.org/system/files/atc25-gupta.pdf).
  Figure 6 / Section 4 compares a normal flash-cache read with a
  bounded fallback to another storage path. The important idea for
  ZeroS3 is correlated delays: repeating the same page-cache lookup
  is not the same as taking an independent route. Test the separately
  placed dictionary copy as a separate arm, with full proof.
- [Ye et al., Cache-Centric Multi-Resource Allocation for Storage
  Services, FAST 2026](https://www.usenix.org/system/files/fast26-ye.pdf).
  The HARE measurements model cache memory, I/O, CPU and network
  jointly: extra backend or CPU work remains a cost even if visible
  latency improves. Report GETs, dictionary decodes and time to
  drain losing work separately.
- [Apache DataFusion metadata-cache issue #22553 (May 2026)](https://github.com/apache/datafusion/issues/22553).
  A maintainer's issue describes a get/load/put gap that permits
  duplicate metadata work and proposes an integrated loader. This
  supports locating coalescing at the decoder, but isn't evidence
  for copy hedging or ZeroS3 speed.
- [Go x/sync/singleflight API (October 2026 release)](https://pkg.go.dev/golang.org/x/sync@v0.25.0/singleflight).
  The documented contract illustrates one load and shared response;
  it is not an imported dependency here. ZeroS3's selected policy
  shares only success and independently retries after a failed
  flight. A test-only bounded alternate is distinct from forgetting
  a key or allowing unlimited callers to become loaders.
