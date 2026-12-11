# MA1229: test descriptor borrowing for verified remote spans

The local span path uses the reference-counted pack descriptor cache,
while the remote branch opens a descriptor per verified span. Try a
borrow only when the descriptor's bound remote overlay is the same
immutable body already selected by the reader. Otherwise release it
and keep the existing fresh-open path. Measure signed raw/DEFLATE/LZRC
ranges, compare descriptor opens and wire bytes, include disabled
descriptor-cache control and unchanged recall/reopen. No read-index,
payload, integrity or tier policy changes.
