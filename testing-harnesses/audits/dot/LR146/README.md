# LR146: Charge canonical JSON materialization separately from framing

**PROMISING** for the portable writer. The following lab result uses
the qualified DF46 composition as a substrate; it is not a change to
a development branch or a file-format proposal.

MA223 measured no durable whole-operation win from optimizing its row
merge. New primary work on materialization and validation motivated
isolating the JSON-to-frame copy instead. We read four accessible
full papers, including two November 2026 author manuscripts. See
[SOURCES.md](SOURCES.md) for findings, transfer limits and Go's API.

Flat portable descriptor encoding uses JSON Marshal (internal buffer
then copied output) and writes the output into a separate contiguous
header/payload/CRC frame. The preview uses the standard JSON Encoder,
writes into a frame-aware buffer and drops only the terminal newline.
Every compared frame was byte-for-byte equal, including HTML-sensitive
text, Unicode, header, CRC32C and SHA-256. The baseline decoded all five
row counts. No validation was removed.

Go 1.27, source SHA-256
`55d839e3c4cb72c6dc1d4f134e5ced84f2516c42672f7eaf0ff1a38807cd9143`.
90 native encodes, five row counts, six rotated triples (old / frame
writer / physically identical old), two forced GCs per measurement,
ordinary GC disabled while timing. Medians, cumulative heap bytes:

| Rows | Stock | Frame writer | Writer / Stock wall | Stock A/A wall |
|---:|---:|---:|---:|---:|
| 0 | 1,672 | 1,512 | 1.55× | 1.05× |
| 1 | 2,776 | 2,360 | 0.94× | 0.89× |
| 128 | 237,112 | 196,184 | 0.94× | 1.17× |
| 8,192 | 14,851,640 | 12,721,752 | 1.02× | 0.97× |
| 65,536 | 136,715,832 | 119,676,504 | 0.88× | 0.97× |

The 65,536-row result saves exactly 17,039,328 heap bytes on a
17,033,655-byte frame; this is **not** a storage reduction or a peak
RSS measurement. Small timings are noisy (notably the empty case).
Paged publication already avoids a full emitted frame when only a
digest is needed; do not replace that path. MA225 checks actual
reconstruction, limit boundaries and production-shaped tests before
selection. No speedup is claimed for full import or disk writes.

Reproduce: add [lab file](code/lr146_frame_test.go.txt) as a root
`_test.go` in the exact MA224 checkout, then run
`GOMAXPROCS=2 GOGC=73 go test -v -count=1 -run '^TestLR146NativeFrame$'`
on two pinned CPUs. Baseline, candidate and duplicate baseline use
the same process. Raw absolute results: [raw/panel.log](raw/panel.log).
