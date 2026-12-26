# DF202 state

- Status: ACTIVE. Contributor slot 3; DF203 integrates, qualifies and publishes.
- Owner token: df202-00ef3b4851a8. Lease until 2026-12-26T06:21:20Z.
- Baseline pin: research/next 6bd62120a22fe0c636871e68e6c891da6e4f0436 (DF196-DF199 complete and integrated, all leases released), engine blob 70e64a20b2d40d1ffc9bbb1d9b13b62156fa763e.
- Predecessor slot DF198: READY, released, integrated at the pin. No recovery needed.
- Scope: **the engine on hosts other than 64-bit Linux with AES instructions.** v0.1.1 compiles for macOS and FreeBSD; the pin does not (31 and 39 errors).
  Compiling is not enough: SEEK_DATA and SEEK_HOLE are swapped on macOS (stores would refuse to reopen, sparse copies would lose data), and Linux call numbers are used on any system.
  Second part: the staged proof tag (GMAC) falls from 11.6 GB/s to 133 MB/s without AES instructions, less than software SHA-256.
- Baseline: the pin; masked CPU features on this host; a FreeBSD 14.5 guest (qemu TCG) to run it; macOS is compiled only.
- Invariants: same bytes, formats and Linux system calls as the pin; what a host lacks is refused or skipped as on a file system without it.
- Not taken: F53 0002 (scrub from the medium; protection is DF201's), F53 0001 (modest), serving (Astra's), 32-bit and Windows (never built).
- Seam: section 16zw, host* functions, stagedTagOf. No store format or feature.
