# MA2007: reuse verified block headers while building remote indexes

Keep a bounded list of the block headers already read when
identifying dictionary references. The table pass reuses these
headers and reads directly into the index output buffer.
Without dictionary records there is no citation pass. A 4,096
header limit avoids opening up an unbounded scratch allocation.

Original entire-pack SHA, per-record checks, table validation
and cached-read fallback stay in place. Index bytes remain
identical to stock at all tested alignments. This is not a
format change or a claim about storage or network traffic.

[MA2006](../MA2006/) measured 20–26% fewer ReaderAt calls in
six ordinary source-derived blocked/native fixtures. CPU was
mixed. Engine Git blob: `d594f296bf941a3daab8a160ea88d1bded84ec4f`. The companion stock helper
is used only to compare derived index bytes in the test.

Eight focused checks and seven race checks passed, including
verified upload, raw and blocked range restore, and bundle
retention. Both Linux builds passed; arm64 was not executed.
