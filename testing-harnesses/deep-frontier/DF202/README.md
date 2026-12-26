# DF202: the engine on other systems, and on processors without AES

Baseline research/next 6bd62120 (DF196-DF199, engine 70e64a20). Contributor slot 3; DF203 integrates and qualifies. MB = 10^6 bytes.
Host: 4 vCPU Xeon (SHA, AES and AVX-512 instructions), 15 GiB, ext4, Go 1.27.5. Guest: FreeBSD 14.5 amd64 in qemu without KVM. "Atlas" is in no branch; F53, DF59,
DF79, DF130, Astra's log and the current source were used. perf-book was not consulted.

## What was missing (cost map on the pin)
- **v0.1.1 compiles for macOS and FreeBSD; the pin does not** (30 and 38 errors). DF59 and DF69 saw macOS fail and passed it on as the state of the baseline. A client on a Mac would have ended with the next release.
- Compiling alone would have been worse. macOS has SEEK_DATA and SEEK_HOLE the other way round: sparse copies would have lost their data, and a store with an unsealed journal would have
  refused to open again. Numbers of Linux system calls were issued on any system with the same processor.
- A staged pack is proven by a GMAC of its records. **Without AES instructions that runs at 133 MB/s, software SHA-256 at 285** (F53 named it and did not measure it in use).
- Compared and not taken: F53's scrub from the medium (protection is DF201's) and its parity kernels (modest); GET serving (Astra's); 32-bit processors and Windows, which never built.

## What was built (zeros3.go, section 16zw; OPERATIONS "macOS and FreeBSD")
1. **One layer for what systems have of their own**: Linux calls by number and only on Linux, times, whences, device numbers, boot ID, freeing of ranges (FreeBSD: only where it frees anything). What
   is missing is treated as on a file system without it; a mount says that it needs Linux. Linux makes the calls it made. No `unsafe`, no build tags, no new file.
2. **`TestDF202CompilesElsewhere`** type-checks the engine for both systems in 5 s, so that this is not lost again unseen.
3. **The staged tag takes the faster of two MACs**, timed once per process: GMAC, or the polynomial of Poly1305 in ordinary multiplications. Tags never leave the process; nothing on disk changes.
4. Two defects that macOS would have shown first, on Linux too where a file system lacks the feature:
   - An update of a directory without an atomic exchange, cut between its two renames, left it missing, its old state in a hidden directory that nothing looked for. The next run now puts it back.
   - Where case or Unicode forms are not told apart, an export into a named stage (restored captures) wrote one of two such files over the other and reported success. It is now an error.

## Results
PUT into a new store over HTTP, medians of 5 interleaved rounds, criteria fixed before (code/tagbench.py, raw/tagbench.jsonl). "Masked": Go told that the processor has no AES, PCLMUL, SHA, AVX, BMI2.

| | server CPU, pin / A/A / DF202 | wall, pin / A/A / DF202 |
|---|---|---|
| random 256 MB, masked | 8.90 / 9.20 / **3.54 s** | 3.98 / 4.08 / **2.42 s** |
| Go source as tar, 142 MB, masked (held out) | 4.96 / 4.51 / **1.84 s** | 2.22 / 2.02 / **1.21 s** |
| random, all instructions | 1.20 / 1.21 / 1.16 s | 0.47 / 0.47 / 0.45 s |
| Go source, all instructions | 0.68 / 0.69 / 0.67 s | 0.27 / 0.27 / 0.26 s |

FreeBSD, run (raw/freebsd.txt, raw/cross.txt):
- 169 existing tests of the paths that changed on UFS: 145 pass, 2 skip; 71 of them on ZFS: 58 pass. Each failure has its reason in the receipt: tools or stubs of the guest, and file systems that free
  space late or not at all. One was the first defect of point 4.
- 1692 files, one sparse, synced from a FreeBSD client to a Linux server and exported on both: equal. The pin's `verify -deep` passes; the store opens on FreeBSD.
- A FreeBSD server killed five times while it was written to: all 111 acknowledged writes are in the store, read on Linux by the pin.

## Limits
- **macOS is compiled and type-checked, not run**; there was none. Its constants are from the system's headers as Go has them, or known values (boot ID, whences).
- The masks show Go's generic code on a fast Xeon, not an ARM board. arm64 ran under qemu-user for correctness only. Speeds in the FreeBSD guest mean nothing.
- Extended attributes are neither read nor written outside Linux. A sealed journal keeps its length on macOS and UFS, so sealing costs space there.
- On ZFS the disk cache was 1-4% over its bound as `stat` counts it. No power loss was tested.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt, all caught ("names" only on a file system that folds case; `ZEROS3_DF202_FOLDS=1` with TMPDIR on
  `zfs create -o casesensitivity=insensitive -o normalization=formD`).
