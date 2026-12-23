# 145: One-open native locator inventory economics

D62-H/T, prior D63 handoff. Independent test-only alternatives against exact DF139 engine `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`, owner `8c8941471b643db3f833a6246fb3f0795041c396`. Existing native two-pass inventory obtains exact footer hint then scans each real pack. Study direct one-open with per-pack arrays, one-open with 4096-row worker slabs, and latter with whole-file prefetch only for local packs <=16KiB. All call the same native structural scan, repeat test, name identity, exact native locator build and use the real validated pack body/index writer. Fixtures composed of genuine historical Go source 1KiB chunks and ELF 64B unique chunks; controlled distribution of record counts, deliberate ordinary cross-pack duplicates in multifile lanes. Every index primary and pack info, clash list, and all known lookup identities compared against native. No external endpoints, no weakened proof.

Six rotating paired repetitions per lane on TMPFS and actual ext4, page-warm (files recently built). All wall clocks are medians in ms. B is total allocation per full inventory rebuild, not peak.

| FS / packs × records | Native | Single | Arena | Prefetch | Native B / single B |
|---|---:|---:|---:|---:|---:|
| tmpfs 1600 × 1 | 9.34 | 4.69 | 4.79 | 4.51 | 2.39M/2.09M |
| tmpfs 800 × 8 | 4.76 | 3.21 | 3.20 | 3.44 | 1.78M/1.91M |
| tmpfs 100 × 64 | 1.14 | 0.98 | 0.98 | 1.02 | 0.99M/1.31M |
| ext4 1600 × 1 | 8.44 | 5.36 | 5.37 | 4.87 | 2.54M/2.17M |
| ext4 800 × 8 | 6.07 | 4.12 | 3.58 | 3.97 | 1.86M/1.95M |
| ext4 100 × 64 | 1.33 | 1.23 | 1.20 | 1.21 | 1.00M/1.32M |
| tmpfs 8000 × 1 | 37.91 | 20.85 | 20.30 | 18.78 | 9.75M/8.27M |
| ext4 8000 × 1 | 42.88 | 26.79 | 29.76 | 28.48 | 10.77M/8.78M |
| tmpfs 1000 × 128 | 15.83 | 15.22 | 15.82 | 15.76 | 8.64M/15.17M |
| ext4 1000 × 128 | 14.83 | 14.60 | 15.65 | 12.88 | 8.74M/15.21M |

Every one-open arm halves actual pack opens (8k tiny 16k→8k). Large dense cost is duplicate arrays and their second copy, even when arena removes individual allocations. No universal default. Small-file single-pass is promising and deserves an automatic bounded local admission; prefetch adds payload reads, its gains are inconsistent and it is not needed to realize the principal improvement. No remote or cold-media claims. Native conditional policy and exact fallback/qualification are explored separately; no production changes here.

Reproduce with Go 1.27, test code here, ZEROS3_LZRC131_ROOT containing historical input paths matching source.sha256. Run `go test zeros3.go zeros3_backlog_inventory145_test.go -run '^TestBacklogInventory145(Scale)?$' -v`. Second filesystem with explicit TMPDIR on ext4, ensure several tens of MiB free and same filesystem for staging/fixtures. Source before scale addition preserved as initial-code.go.txt. Both test scales, both filesystems pass.
