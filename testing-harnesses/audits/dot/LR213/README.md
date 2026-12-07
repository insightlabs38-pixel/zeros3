# LR213: AArch64 branch identity, with and without storing a new table

**Complete, offline storage diagnostic.** [Arm AAELF64](https://github.com/ARM-software/abi-aa/blob/main/aaelf64/aaelf64.rst#relocation) defines signed, PC-relative instruction offsets for AArch64 jumps/calls. [Chromium Zucchini’s reference model](https://chromium.googlesource.com/chromium/src/components/zucchini/+/280928f84e9d8912d49296c145ee337524326ec5/README.md) separates location from target identity; [Courgette](https://www.chromium.org/developers/design-documents/software-updates-courgette/) discusses transform/correction tradeoffs. ZeroS3's existing executable path is Go x86-64. This prototype only prices AArch64 B/BL target identities at exact named ELF entries; normalized data is never executed or published.

Build three ~1.69 MB Linux/arm64 Go binaries from generated revisions. Under a fixed 26-bit symbol-key rule, each has 13,662 candidate sites targeting 1,872 symbols. Reject per-image key collisions, record exact offsets and reverse the transform to byte-identical original SHA-256. Price novel content-defined chunks with a simple 4/16/64 KiB gear-style model and compress the unmatched bytes with zlib; this is not the native ZeroS3 planner or physical-storage accounting.

| Representative full-image arm | Raw compressed B | Normalized + independent table B | Normalized + derived-table B |
|---|---:|---:|---:|
| r0→r1, 4 KiB | 315,811 | 327,284 | 312,999 |
| r0→r1, 64 KiB | 535,109 | 540,783 | 526,498 |
| r0→r2, 16 KiB | 405,228 | 410,888 | 396,603 |

All 18 modeled cells lose with a standalone target-address dictionary (~22.5 KB compressed). Deriving the reverse map from each canonical unstripped ELF's unchanged symbol tables lets a compressed ~8.2 KB site list recover 0.2–2.1% for full images. That lane must read up to 116,930 bytes of symbol/string tables when cold and cannot assume stripped binaries have them; no native range path or selection. Before expanding to more instruction classes, compare this thin layout with a compact exact indexed symbol projection on native CDC and a held-out set of real Go/ELF versions. No dependency or format added.

Reproduce: run lr213_arm_fixture.py GO_EXECUTABLE BUILD_DIRECTORY, then lr213_arm_normalization.py BUILD_DIRECTORY. Generated sources and binaries are disposable; reports retain all three input digests and aggregate counts.
