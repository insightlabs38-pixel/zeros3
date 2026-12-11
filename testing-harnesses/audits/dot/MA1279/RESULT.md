# MA1279: one SHA state for pack identity and signed whole-object digest

Three test-only variants on MA1226's builder: separate whole-object and
pack-prefix digests; one digest state with a checkpoint at the footer;
the latter plus bounded immutable raw-record subslices. All variants
verify the layout, pack ID, raw-record SHA and raw page SHAs. Six
interleaved triples at two page alignments on six sealed packs, totaling
72 pack/alignment triples. Every SHA and index byte matched.

| Cohort | Median CPU ms: separate / fused / direct | Median allocation bytes: separate / fused / direct |
|---|---:|---:|
| Raw release archives | 54.63 / 40.96 / 40.44 | 1,753,968 / 1,555,344 / 359,312 |
| Blocked DEFLATE | 5.27 / 2.71 / 2.66 | 543,360 / 395,584 / 395,584 |
| Native LZRC | 4.30 / 2.13 / 2.00 | 465,360 / 383,792 / 383,792 |

The fused lane saves one pass over the full prefix and no longer needs
the baseline `io.Copy` scratch allocation for that pass. Raw direct
access saves a live copy/slab in a cohort that actually contains raw
rows; the compressed controls do not exercise it. The snapshot is held
in all arms, outside measured allocation. Signed checks in the fixture
run the unchanged offload path as a cohort control, not the experimental
engine path. No outcome is a complete-offload timing yet.

Reproduce using MA1226's qualified engine, MA1232's helper, MA1274's pinned
archive inputs and the focused command in `run.sh`. A product candidate
must keep the snapshot owned by the attempt through whole verification
and keep the current independent remote readback and stub proof.
