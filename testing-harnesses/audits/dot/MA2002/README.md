# MA2002: build the remote read index without weakening validation

Four rotated triples at three object alignments across two
valid raw packs and one valid restarted/block pack. Warm ext4
ordinary files; ReaderAt bytes below are application-level and
are not physical device traffic. Every variant returns exact
old read-index bytes and retains body SHA/record checks.

| Pack case | Stock ReaderAt calls / bytes | No-dict prescan and header reuse | Whole owned snapshot |
| --- | ---: | ---: | ---: |
| 1.20 MB raw | 58 / 2,402,256 | 58 / 2,402,256 | 1 / 1,201,304 |
| 0.65 MB raw | 34 / 1,292,261 | 34 / 1,292,261 | 1 / 651,805 |
| 1.66 MB blocked | 241 / 1,710,820 | 241 / 1,708,588 | 1 / 1,657,996 |

The bounded snapshot reduces local bytes but adds approximately
0.66–1.66 MB allocation and was slower in every median case
on this warmed setup. The first candidate did not materially
move CPU or call counts. Neither is a patch recommendation.
Next isolate repeated verified block-table header reads and
per-record scratch, not another whole-pack copy.

Reproduce on the pinned DF79 package with this generator and
test, MA2002_EXT4 set to a writable ext4 directory:
go test -short -v -run '^TestMA2002RemoteIndexBuildReadGeometry$' -count=1 .
