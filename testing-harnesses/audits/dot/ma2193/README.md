# MA2193: Qualify compact offloaded-pack read indexes

Apply  to DF81 commit  (engine blob ). Candidate engine: . The patch changes only the parsed representation and corresponding existing test accessors. Buffers above the uint32 limit retain the original layout; ordinary indexes alias validated wire headers and retain one four-byte payload offset per row. This keeps all on-disk bytes, digest checks, capped payload views, delayed whole-record fallback, and cache charging unchanged.

**Evidence.** MA2186 native fixture: 18% lower retained backing and 81% lower parser allocation. MA2190 verified 882 signed responses and found no consistent end-to-end speedup. MA2192 separately tested backing-aware accounting; accounting and LRU alternatives are not in this patch.

**Qualification (Go 1.27.0).** Zero-fuzz patch apply and byte-for-byte readback; 7 focused tests; 6 race tests; 126 measured exact signed range responses per focused/race run with all parsed indexes confirmed compact and zero remote traffic in the timed lanes; Linux amd64 and arm64 builds; source fingerprint refreshed and all producer digests unchanged. No root/full suite claim.

Reproduce on the pinned source with , then apply the patch and copy  into the repository root. Run:


