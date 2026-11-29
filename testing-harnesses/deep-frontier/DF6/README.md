# DF6 exact Zstandard reconstruction

The [registered experiment](PREREGISTRATION.md) separates wire-byte sharing,
sharing of normalized sequence decisions, and retention of semantic
plaintext. The target is the upstream compressed output that clients
download. The Zstandard reference CLI and an independently implemented
native exact parser checked the decoded plaintext identities.

## A smaller working window for the same original wire

All six authentic development packages declared 32 MiB windows. They
decoded to 491,520–1,638,400 B of plaintext and resolved backward matches as
far as 444,928–1,620,480 B. The existing exact Zstandard intake refused
the declared windows before inspecting those distances.

The opt-in projector verifies one dictionary-free frame with a bounded
diagnostic window and decoded extent. It derives the smallest representable
working window that covers the resolved backward distances and the same
maximum block size. If an exact transform fell back on a raw compressed
block, the proven total decoded extent supplies a conservative bound.
It replaces the advertised byte in the encoder's view. On publication an
ordinary seekable Zstandard authority body holds this projected wire
image, and an existing COPY/ADD authority record reconstructs the original
header and body. The working windows for the two directly measured
installations were 786,432 B and 1,703,936 B. The original wire SHA and
range bytes were independently checked after reopening.

The existing native decoder and format perform the replay. A binary
built from the preceding DF5 commit accepted and deep-verified the
projected store. No new persistent format was needed. Qualification also
covers wide declarations outside the diagnostic bound, dictionary
headers, concatenated frames, truncation, checksum failure, unsupported
inherited entropy tables and canceled analysis. Ordinary admission keeps
the existing policy. The callable projector resides in the engine as a
specialized research capability. The comparison drivers select it
explicitly.

## What crosses releases

FSE encodes sequence symbols with reverse, table-specific state. Literal
Huffman descriptions and sequence repeat modes change across blocks. The
raw bytes of an apparently related block may share very little even when
their decoded neighborhoods align. The compressed-source nomination
prototype used decoded-content anchors only to propose wire locations.
The existing bounded bit matcher verified every COPY. Across four real
development targets it saved 0, 13, 8 and 13 B of packed program data
versus the generic wire matcher. It changed no allocation-unit result.

The exact sequence experiment uses the codec's explicit literal length,
match length and original offset code. It can copy complete runs, or copy
their length decisions and correct sparse offset changes. Each selected
unit reconstructs its entire canonical tape and the native FSE encoder
reproduces the exact projected compressed stream. This separates decisions
from the table that happened to encode them. Sparse offsets improved some
distant pairs. On the close Zstandard package-only rebuild the exact-copy
variant was stronger. It reduced a 440,753 B packed explicit target tape
to 56,276 B, with 437,510 B of packed source tapes required. The two
independently modeled tapes used 506,393 B. An isolated saving of 12,607 B
remained before tables, basis locators and physical placement.

Smaller fragments across existing modeled tapes shared some bytes, yet
every tested fragment size increased even the packed-plus-descriptor
estimate. For the close pair, the best split cost 524,507 B versus
506,393 B unsplit. Existing virtual descriptors also refuse these
small virtual component sizes. The compatibility work would therefore
purchase a more expensive representation on this evidence.

## Full native closure and access costs

| Development history | CDC (B) | Native generic wire patch (B) | Modeled projection (B) | Explicit projection (B) | Projection with optimized bases (B) |
| --- | ---: | ---: | ---: | ---: | ---: |
| jq, three versions | 819,200 | 782,336 | 1,343,488 | 1,544,192 | 827,392 |
| zstd packages, three versions | 1,589,248 | 1,593,344 | 2,174,976 | 2,723,840 | 1,597,440 |
| zstd, two close repacks | 1,077,248 | 1,064,960 | 1,265,664 | 1,638,400 | 1,085,440 |

The physical breakdown explains why less residual data did not carry
over. The jq projected plaintext closure charged 954,448 B of packed
components before any codec metadata, larger than its entire native
CDC store. The corresponding zstd history charged 1,366,367 B, leaving
222,881 B before all other costs. Its modeled description used 770,460 B.
On the closest repack pair the real plaintext closure charged 707,565 B.
Against the full CDC store that leaves at most 369,683 B for all
other costs. The best explicit residual plus its source tapes alone need
493,786 B. This conditional bound uses the measured native plaintext
layout and generous zero cost for remaining metadata. A different
plaintext substrate could change it.

The native archive optimizer selected CDC for every working-window
basis offered in these development histories. Giving it eligible
projected payloads exposed the canonical candidate portfolio without
forcing an unfavorable selection. With read weights zero, it analyzed all
six projected containers with zero canonical refusals and selected no
replacement. The optimizer's best composed outcome
made the projection close to direct CDC, with additional physical
records for restoring the original. All snapshot and pruned cases were
deep verified. In the generic wire lane, retiring the base name often
left it carried as the only reconstruction basis.

Explicit decisions traded physical data for access. The zstd three-version
trace used 1.97 s of process CPU with explicit projection versus 4.51 s
with modeled projection. Sampled 4 KiB p95 decreased from 46.7 to 6.4 ms,
and whole p95 from 196 to 69 ms. These are signed local measurements,
with the same request classes, published history and native reconstruction
contract. Earlier standalone sampled restarts showed zero plaintext
history bytes for explicit decisions. The native read path still paid
for reconstructed blocks, consistent with FSE state and literal
regeneration. Direct CDC used roughly 0.04–0.05 s process CPU in the
development histories.

## Independent release histories

The frozen panel ran through two independent verified downloads, reversing
the lane order within each history. Across both runs,
9,152 signed observations matched their exact expected status and bytes.
The independent CLI checked whole reconstruction for both patch levels.
These are retained visible histories on the measured Linux filesystem,
including all required dependency data and store metadata. All 82 physical
receipts matched across the two runs. The standalone
patch column includes the complete raw basis and its selected patch files.

| History | CDC (B) | Archive (B) | Generic wire (B) | Modeled projection (B) | Explicit projection (B) | Optimized projection (B) | CLI patch (B) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| findutils, two versions | 884,736 | 737,280 | 737,280 | 1,216,512 | 1,404,928 | 892,928 | 729,088 |
| findutils, three versions | 1,372,160 | 1,224,704 | 1,224,704 | 2,228,224 | 2,535,424 | 1,380,352 | 1,216,512 |
| libpng, two versions | 548,864 | 548,864 | 475,136 | 819,200 | 946,176 | 557,056 | 540,672 |
| libpng, three versions | 806,912 | 733,184 | 655,360 | 1,085,440 | 1,282,048 | 815,104 | 790,528 |

Block-aligned wire selection yielded the same physical allocation as
generic wire selection in both three-version histories. The signed trace
median process CPU across confirmation histories and passes ranged from
0.036–0.037 s for CDC and 0.047–0.052 s for archive, compared with
2.34–2.43 s for modeled and 1.12–1.15 s for explicit replay. Optimized
projected bases reduced this to 0.058–0.065 s with additional allocated
space over CDC. The CLI comparison has no signed random-access lane.

Retention changed what paid. In the findutils three-version history,
archive and generic wire both allocated 1,224,704 B before pruning.
After removing the snapshot and earlier names, archive used 516,096 B
and generic wire used 946,176 B. The preserved underlying dependencies
explain why a visible-state tie need not survive pruning.

To isolate the header restoration cost, the dev-only wrapper control
served each of the same projected bodies directly, with the changed
header accepted in its expected output, and alternated that with exact
original-output restoration. Removing the wrapper lowered mean process
CPU from 5.47 to 4.32 s modeled and from 2.25 to 1.82 s explicit. Read
verification and input body were unchanged. Most observed CPU therefore
remained in authentic codec replay and its data reads even with the
hypothetical zero-cost header edit. The underlying component-price
bound and signed native comparisons rule out carrying the measured
explicit tapes as a competitive retained representation in these histories.

## Decision

Native opt-in window projection is useful for exact bounded intake of
these frames. It introduces no new persistent format. It is an
access capability with a measurable storage and read cost. The
block-alignment and normalized residual prototypes remain experimental.
For the tested packages, wire deltas and native archive produce better
end-to-end operating points. A future Zstandard effort would need to
bring both plaintext and entropy decisions under the measured closure
budget and retain independent restart semantics. Evidence here applies
to small, framed Arch packages under the listed limits. Dictionary-backed
frames, multi-frame streams and large model traces require independent
work. Format references and prior-art comparisons are recorded in the
[preregistration](PREREGISTRATION.md).
