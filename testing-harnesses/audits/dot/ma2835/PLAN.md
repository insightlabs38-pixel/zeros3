# MA2835: price ordinal reads from compact candidate indexes

Follow LR806 on two real V2 pack indexes. Compare existing 52-byte
rows, direct 43-byte rows, and 32-row anchored geometry. Check every
decoded row and full digest before timing. Separate fixed-seed point
queries from a forward scan that can carry the prior offset. Report
cached byte-buffer CPU only; this doesn't measure locator search,
range transport, end-to-end serving or encode CPU. No pack is
written or even assigned a candidate file ID. Preserve whole pairs.
