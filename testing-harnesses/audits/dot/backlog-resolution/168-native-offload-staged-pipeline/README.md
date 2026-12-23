# 168: Overlap two verified offload staging groups, keep stub publication ordered

F23-I008. Exact DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Existing native online offload uploads and verifies one complete remote object, then publishes member sidecars/stubs before starting next. Experimental split of the native existing implementation keeps the local files open, exact upload and full SHA-256 readback before any publication, and serializes unchanged sidecar/stub phase including its native reader lease. Bounded stage window of two groups; at most one next group held while current group publishes. No change in actual remote verification, format, sidecar/stub semantics or default in this experimental patch.

Four actual two-pack native bundles from real CLDR/ELF data, ~4MiB each, eight native pack files. Owned loopback S3 endpoint and shared independent up/down token bucket, 80ms per HTTP request, 100/1000 Mbit shaped rates; not WAN/provider results. Two paired rotations each. Native ordinary reader lease precheck and exclusive publication condition. Actual complete full-body readback SHA, exact full pack scan after Store reopen, one native recall per lane verified against original bytes.

| Shaped rate | Serial median wall | Staged median wall | Serial/staged median process CPU |
|---|---:|---:|---:|
| 100 Mbit | 5.419s | 3.873s | 1.273 / 1.666s |
| 1000 Mbit | 2.531s | 1.441s | 0.756 / 0.538s |

Wall -28.5%/-43.1%, actual same 16,796,204 uploaded and fully verified bytes; 17,320,620 GET bytes, 12 GETs, 4 PUTs, 4 HEADs, exact same allocated stub bytes98,304. Extra GET bytes are normal native stub/read-index verification. Initial ordinary panel incorrectly required all GET bytes equal full-body readback and failed eight lanes; retained initial raw and source. Corrected premise still requires full-body proof, exact transfer counters against local proxy and identical actual transfer geometry; then full native reopened pack scans and recall all passed. No weakening of any native check.

Promising, separate native integration pending conservative eligibility (small groups only so bounded upload/FD resources), actual remoteOffload grouping, terminal errors/lease handling and full-byte verification; do not claim direct prototype is default. Exact experimental source replay in raw; producer stamp intentionally unmodified because this test doesn't use plan cache and no native patch accepted. Reproduce exact owner + experimental patch, Go1.27 GOMAXPROCS=2, ZEROS3_LZRC131_ROOT, TestBacklogOffload168. No cumulative.
