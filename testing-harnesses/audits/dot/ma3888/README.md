# MA3888: clean append-only CID assembly in CAR replay

The native whole/range paths already stage the selected section
in output scratch. Append exact CID bytes directly to that scratch
instead of allocating a temporary derived CID and copying again.
Keep a single writer call, authenticated payload fetch, canonical
varint width, original index construction and storage format.

Four pinned public direct archives reproduced exact bytes, with
three also checked through signed native clips and whole reads.
Ordinary/race, read-only producer check, both Linux builds and
exact forward/inverse are the standalone gates. No change to
index digest borrowing, sparse seek selection or memo handling.

Independent MA3868 priced the append-only arm: wide index-hot full
CARv1 allocated 797,016→710,952 B and CARv2 809,368→723,288 B,
each 3,074 fewer allocation events. Timing was mixed; short clips
saved only 112 bytes. This is distinct from MA3882's small-clip
work and not meant to share independently generated stamps.
