# MA2174: Validate only the current generation for wide grouped publication

A grouped pin/delta update with at least 64 typed pieces needs the prior committed generation, not all of its decoded arrays. The generation query follows the original lookup, retired/missing handling, full CRC, record shape and length checks, and content hash check. It exposes only the generation and presence to the locked appender. Small/rep and legacy uses retain their original full materialization. The patch includes the MA2167 bounded full-detail piece sizing under one source stamp; do not stack.

[MA2171](../ma2171/) held the already qualified typed closure, wide framing and complete decoder sizing fixed. It found around 5% lower allocations on durable wide writes, with identical grouped files and unchanged sync counts. Durable timing was mixed and is not a general speed claim. The focused 64-piece pin/native delta test checks the real persisted checksum-protected frame and exact object output, and confirms a repeated generation still fails before publishing.

Apply from pinned DF81 4074ce8 for engine 57f2f818c9bb5c1f3255759478299a5c78d5c490. Wide frame staging MA2162 and the integrated MA2160 portfolio are separate artifacts.

Ten focused and eight race cases passed, plus 144 exact proof/layout comparisons, 54 exact signed responses, both Linux builds and fresh portable application.
