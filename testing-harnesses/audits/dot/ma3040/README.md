# MA3040 · Qualified scoped shared delta-base reader

[Standalone patch](sealed-df9293-bundle-planner-with-typed-delta-base.patch)
against integrated DF92/93 commit `619728c8156c3cf814211c0eee9e356c83e35194`.
Includes MA3033 and only the independently tested shared-base change.
Incoming manifest parsing is unchanged. Do not stack stamped patches.

12 focused and 12 race groups passed, including both corrupt-base
controls, canonical full/delta, portable restore and I/O errors.
Exact reapply, both Linux builds and unchanged producer closures.
[MA3038](../ma3038/README.md) measured 13–24% lower CPU and
19–39% lower allocation on warmed packed repeat delta imports;
full-import allocation was flat. No first-write speed claim.
