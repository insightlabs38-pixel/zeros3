# MA1785: bounded unknown-length HTTP ingest probe, first prototype

Test-only on pinned DF79. For a normal signed PUT with no declared length, peek 256 KiB before choosing the physical sink. Only inputs reaching the threshold use an existing direct pack writer; short requests retain the original loose writer, known lengths are untouched, and the pack-count cap still applies. The real unknown stream length is not fabricated. Three rotated ext4 repeats of small, medium, and mixed workloads. All PUT status/ETags match, expiry is applied by normal prune + GC, and all surviving signed sampled ranges match after reopen.

| Cohort | Loose chunk count before expiry, original → probe | Final allocated bytes, original → probe | Allocated memory during ingest, typical |
|---|---|---|---|
| 64 × 16 KiB | 64 → 64 | 782,336 → 782,336 | 3.15 → 20.40 MB |
| 64 × 384 KiB | 431 → 0 | 6,037,504 → 3,358,720 | 4.38 → 27.67 MB |
| 48 × {32 KiB, 256 KiB, 2 MiB} | 614 → 18 | 8,544,256 → 5,111,808 | 5.29 → 28.35 MB |

The medium arm created one pack per request rather than one loose file per chunk; exact counts are in the receipt (64 new packs instead of 431 loose files in that arm). All short objects paid for a fresh probe buffer unnecessarily. Middle-sized wall results were mixed under fast/slow host samples; no throughput claim. Buffer allocation, pack indexing/maintenance, and lifecycle controls must be considered before deployment; this version is ruled out for general use.

Reproduce on a disposable pinned DF79 copy: `python3 generate.py zeros3.go`, gofmt, add the root test, and run `go test -short -v -count=1 -run '^TestMA1785UnknownLayoutLifecycle$'` on ext4 via `GOTMPDIR`.
