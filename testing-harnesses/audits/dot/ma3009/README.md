# MA3009 · Preferred DF92/93 direct-count and catalog portfolio

[sealed-df9293-portfolio-direct-counts-and-catalog.patch](sealed-df9293-portfolio-direct-counts-and-catalog.patch)
applies to DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`,
owner engine blob `bcdd973656f44d850732d9949b40186f7c7b0b07`. It
supersedes MA3004 plus standalone MA3002. Do not stack source stamps.
Both catalog edit regions matched the exact integrated baseline
before composition; producer closures and original file/wire formats
were preserved. Physical-read order, weighting, smaller scratch,
compact inventory, and unqualified export work stay out.

All 20 normal and 20 race groups passed. Each phase matched
36 signed archive queries plus 36 ranges, 96 signed abrupt-regroup
checks, the 30 bounded hashes, DF92/93 integration, and damage,
concurrent stats and Verify. Exact reapply and Linux amd64 and
arm64 builds passed. No fresh full root-suite run.

Use MA3004 instead if you need the direct count without catalog
changes. See MA3000 and MA3001 for the separate measured results.
