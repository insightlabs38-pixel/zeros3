# Reproduce MA272

Apply the lab patch with zero fuzz to selected MA269 source SHA-256 `57d03fda79888d8cbfab0207e1f5ef1bfff20d971331a3a34e8087fff993017c`. Batch cutoff is a lab-only test variable. Go 1.27, ext4 TMPDIR with native st_blocks, GOMAXPROCS=2, GOGC=73, one pinned two-CPU pair. Run each test separately with zeros3.go and the corresponding MA272 test source (helper names intentionally overlap).

- ma272_layout_test.go: all-live 64/96/128/192 KiB.
- ma272_retention_test.go: current expiry + native history prune, offline GC and reopened verification at 64/192 KiB.
- ma272_repack_test.go: same plus runtime raw repack, recorded byte read/write/delete, reopened deep verification.

Physical totals add manifest files and segment/pack bodies, not journals or filesystem-wide allocator metadata. The three receipts use independent scratch stores; comparisons share fixture geometry. Survivor cohort is deterministic (one in five); not production prevalence. Do not run these mutating experiments against any existing store.

Lab output SHA-256: 5f0837893a10881abe07ba3b51ec8e25b8a78c07129e02b0f439b898c2b8760d.
