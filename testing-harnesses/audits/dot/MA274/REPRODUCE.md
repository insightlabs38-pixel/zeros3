# Reproduce MA274

Use exact MA271 source SHA-256 `3e3added4bdd1b4ae3d1246e78bb23923b9a53ebc8aef268720c4f9d78a0b576`. No source patch. Use Go 1.27, GOMAXPROCS=2, GOGC=73, a pinned core pair and ext4 TMPDIR, and run each test file separately alongside zeros3.go. One test reassigns the existing segment target variable, not the inline-record cutoff. Test directories are newly created disposable native stores.

Fields: survival cohort, target bytes, files/physical bytes before expiry, files/physical after ordinary GC, files/physical after repack, pack-file bytes written by repack, wall ns for setup (not qualified), and verified survivors. Background format/journal files and filesystem allocator metadata are excluded. Swapped pairs preserve 81 survivors but move 13 into other cohorts. Do not run mutating tests against existing stores.
