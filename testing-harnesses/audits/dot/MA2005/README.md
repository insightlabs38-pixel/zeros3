# MA2005: reuse verified block headers while deriving a read index

Build the exact ordinary read index without skipping the complete
pack SHA or any per-record checks. For a pack with dictionaries,
retain the headers already read to identify the cited dictionaries.
Read the rest of each table directly into the candidate's owning
output buffer. The stock and both prototypes produced identical
index bytes across three object alignments and four rotated triples.

| 1.66 MB pack: 62 blocked records and two dictionaries | Stock | Header reuse |
| --- | ---: | ---: |
| Local ReaderAt calls | 241 | 179 |
| Local ReaderAt bytes | 1,710,820 | 1,706,356 |
| Cumulative allocations | 241,944 B | 228,488 B |
| CPU median | 1.121 ms | 1.095 ms |

ReaderAt data is not physical disk traffic. The first draft
(MA2002) did not reduce this pack's call count. Raw-pack controls
remain flat; there is no whole-offload speed claim. Keep as an
experiment until larger ordinary source-derived codec fixtures
show a substantial benefit.

Reproduce on DF79 with the MA2002 and MA2005 generators in that
order, this test, MA2005_EXT4 on ext4 and the
TestMA2005RemoteIndexHeaderReuse Go target.
