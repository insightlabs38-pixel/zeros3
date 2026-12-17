# MA4900: compact accounting for unchanged native windows

One pristine DF123/124 producer stamp. The unchanged decision still
validates both descriptors and the same whole-object identity. After a
successful decision, retain only count, logical bytes, and chunk
occurrences for unchanged members, instead of retaining full decoded
source descriptors across the transfer window. Apply the same totals
at the same end-of-window point. Transfer, changed commits, failures,
ETag preconditions and all wire fields remain unchanged.

[MA4898](../ma4898/RESULT.md) held a real signed plan with 15 wide
objects and 46,110 references at a forced GC. Live post-GC process
delta fell from 4.199 MB to 0.009 MB ordinarily (4.203 MB to
0.009 MB under race), five of five paired wins in both. That is not
RSS, peak heap, request allocation, or speedup evidence. Validation,
parsing and wire transfer still do the original work.

Eight focused ordinary/race groups cover two-peer signed unchanged
and mixed windows, actual conditional changed commit and exact range
read, fallback, window overlap and affected replication paths.
Three focused retire-all groups passed. No code changed outside the
audit branch, and the patch affects no stored format.

Both Linux builds and independently verified byte-exact forward and
inverse patches are included.
