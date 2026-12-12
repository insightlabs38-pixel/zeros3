# MA1786: reuse the CDC buffer to choose a sink for unknown-length PUT

Test-only DF79 prototype improves MA1785 without allocating another per-request prefix buffer. Choose the existing pack sink after collecting at least 256 KiB in the normal reusable CDC buffer; use a 24-record initial slice hint that still grows as needed. A short stream keeps the original loose sink. Known-length requests and multipart calls are unchanged. Mixed inputs arrive in 4 KiB fragments. Three rotations with incumbent, allocating MA1785 probe, and this candidate; exact HTTP PUT status/ETags and signed reopen reads. No product or format change.

| Workload | Incumbent median alloc | Allocating probe | Reused CDC buffer | Final allocated disk, incumbent → reused |
|---|---:|---:|---:|---:|
| 64 small | 3.55 MB | 20.85 MB | 3.03 MB | unchanged at 782,336 B |
| 64 medium | 5.42 MB | 27.67 MB | 5.34 MB | 6,037,504 → 3,358,720 B |
| 48 fragmented mixed | 5.36 MB | 29.00 MB | 13.53 MB | 8,544,256 → 5,111,808 B |

Medium allocation count dropped ~51% in this fixture; median allocated bytes were near control and individual paired values varied. The mixed workload still allocated more bytes (despite fewer allocations), so this is not a general throughput patch. Medium wall time improved 45–46% in two repeats and regressed 30% in one; small and mixed timing also noisy. Pack count, shared survivors, size caps, and actual client streaming need separate tests before considering a default.

Reproduce by applying MA1785 `generate.py` and then this directory's generator to a disposable DF79 source; gofmt; add this root test; run `go test -short -v -count=1 -run '^TestMA1786UnknownLayoutLifecycle$'` using **GOTMPDIR** on ext4.
