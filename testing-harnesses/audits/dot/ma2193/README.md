# MA2193: Qualify compact offloaded-pack read indexes

Apply `df81-remote-compact-index.patch` to DF81 commit `4074ce8cc838b1dfee37962979978d1adcefa1ea` (engine blob `35aa81b3156f777d4d929b35fd3ea93998caff60`). Candidate engine: `876487109ba1e3321b96a21d8d43165430667c86`. The patch changes only the parsed representation and corresponding existing test accessors. Buffers above the uint32 limit retain the original layout; ordinary indexes alias validated wire headers and retain one four-byte payload offset per row. On-disk bytes, digest checks, capped payload views, whole-record fallback, and cache charging are unchanged.

**Evidence.** MA2186 native fixture: 18% lower retained backing and 81% lower parser allocation. MA2190 verified 882 signed responses and found no consistent end-to-end speedup. MA2192 separately tested backing-aware accounting; accounting and LRU alternatives are not in this patch.

**Qualification (Go 1.27.0).** Zero-fuzz patch apply and byte-for-byte readback; 7 focused tests; 6 race tests; 126 measured exact signed range responses per focused/race run with all parsed indexes confirmed compact and zero remote traffic in the timed lanes; Linux amd64 and arm64 builds; source fingerprint refreshed and all producer digests unchanged. No full-suite claim.

Reproduce on the pinned source with `git apply --check df81-remote-compact-index.patch`, then apply the patch and copy `ma2193_test.go` into the repository root. Run:

```sh
go test -short -run '^Test(DF23ReadIndexParse|DF23RemoteSpan(Raw|Blocked)|DF23DiskCache(Restart|Eviction)|DF45ProducerIdentity|MA2193SignedRemoteCompactIndexHoldout)$'
go test -race -short -run '^Test(DF23ReadIndexParse|DF23RemoteSpan(Raw|Blocked)|DF23DiskCache(Restart|Eviction)|MA2193SignedRemoteCompactIndexHoldout)$'
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build zeros3.go
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build zeros3.go
```
