# MA3952: qualified standalone verifier frame reuse

Keep the same checked positional reads and both digest passes.
The metadata verifier now reuses its already allocated 64 KiB
frame for the tree walk. Each call decodes owned values before
another child overwrites the frame. The standalone patch does
not alter the decoder, first scan, page format, or producer rules.

Four normal and three race groups, both Linux architectures,
producer stamp, and exact forward/inverse. The owned-values test
traverses nested branches with one overwritten source buffer,
and stock metadata and portable snapshot checks pass. See
[MA3938](../ma3938/README.md) for independently measured real
archive savings (about 127 KiB per 25-page verification), not a
physical read reduction. Combined candidate and disk factorial
are stages, not yet measured by this patch.
