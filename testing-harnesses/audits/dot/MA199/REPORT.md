# MA199 complete: allocation-free per-row staging in native locator cursors

The compiler moved the stock ReadFull row to the heap each time the cursor
read another digest group. Decode into the same locRec from a transient
borrow of the reader's current row, then consume it. Borrowed bytes never
escape or survive consumption. Keep checksum, locator binding, and all
ordering checks, including the existing short-EOF reporting. No changes to
writer format, authentication, cache, or the meaning of a returned row.

**Isolated native rows:** 1M scan went 76.16→50.76 ms and
68,161,072→1,052,208 B. At 4M it went 321.92→179.10 ms and
268,968,160→532,704 B. Those are stock-vs-borrowed medians in the rotated
instrumented binary, with independent exact SHA for every row stream.

**Real ext4 derive/merge/fsync:** Against exact clean binaries, 1M in four
runs: **266.11→207.13 ms**, **72,601,664→5,486,960 B**; 4M in two runs:
**955.28→753.80 ms**, **283,007,568→14,571,928 B**, and more than four
million allocations removed. These are total allocated bytes, not peak RSS.
Identical rendered file SHA-256 across all three exact binaries and repeats
for stock, retired packs, and dropped bindings (counts 1,048,576; 835,584;
897,024). The independent 4M render also matched. Private disposable
output, with original native ext4 fixtures read-only.

The reusable cursor-owned scratch alternative had the same allocation
benefit but generally weaker timing in native merges. Also tested a borrowed
writer window, with less consistent isolated results and no demonstrated
independent benefit; the selected patch leaves writer staging alone.

Selected SHA-256:
`62858b23bca32342d6e7b24491f6ebffd1b74854e52d67d8e1dd86d8fac9259e`.

**Qualification:** The selected exact native source passed DF21 differential,
stale-pack, crash/reopen and lifecycle plus FB03 collision under race
(52.614 s), standalone build, and single-file vet. Exact selected patch
reapplied byte-identically to MA198.
