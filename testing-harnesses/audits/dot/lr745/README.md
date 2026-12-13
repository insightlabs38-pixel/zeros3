# LR745: actual extent headroom, without new on-disk behavior

[DisCoGC, FAST 2026](https://www.usenix.org/system/files/fast26-bian.pdf)
combines reclamation of aligned obsolete ranges with relocation, instead of
relocating live neighbors for every cleanup operation. [MINOS, FAST 2027
prepublication](https://www.usenix.org/conference/fast27/presentation/guo)
models separation by invalidation time; [Physical GC in deduplicating
storage, FAST 2017](https://www.usenix.org/system/files/conference/fast17/fast17-douglis.pdf)
explains why shared content does not follow single-file lifetime estimates.

Ask a narrower ZeroS3 question first: after precise retention and liveness
calculation, how many full filesystem blocks lie inside dead pack runs
which would *not* already be reclaimed by removal of a whole dead pack?
Use exact release bodies and native pack entry offsets, actual live roots,
raw/auto compression, and two retention stages. Measure allocated bytes
on scratch shadows of packed files only. Verify every unaffected byte in
those shadows and deep-verify the unchanged originals. The shadows are
not valid ZeroS3 packs and are never opened by any ZeroS3 process. Pack
integrity, online recovery, remote backing and allocation change are
separate questions. No pack format, API or garbage collection change.

Result: all eight cases passed, originals deep-verified, and actual
allocated-byte changes matched the 4 KiB-aligned calculation on every
shadow. Keeping one prior version left no dead records in these fixtures.
After expiry, curl already had 1.18 MB (raw) or 389 KB (compressed) in
whole disposable packs; the incremental partial-pack opportunity was
just 72 KiB or 16 KiB. CMake had no whole disposable pack and only
8 KiB raw or zero compressed in aligned partial ranges. This selected no
new reclaim behavior. Check a layout control before generalizing from
locally grouped source-release history.
