# MA3017 · Standalone verified object diff fast path

[sealed-df9293-object-diff.patch](sealed-df9293-object-diff.patch)
applies to DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`.
It shares the ordered equality/divergence walk and counts one
digest set for equal row lists. Known whole-object identity,
metadata comparison, occurrence bytes and coexisting descriptor
reads are unchanged. The adaptive reservation was excluded
after MA3016's changing-cardinality holdout. No wire or file changes.

MA3014's 16k-row equal cases used 54% less CPU on unique
digests and 29% less on repeated digests in the diff kernel.
The narrower patch passed 22 normal and 22 race groups, plus
both Linux builds and exact reapply, with signed archive pairs
and independent diff math/credential and remote-read behavior.
This is separate from the preferred MA3013 engine portfolio;
do not stack source stamps.
