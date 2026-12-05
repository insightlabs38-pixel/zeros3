# MA73 phase A: cost and I/O evidence

The stock delta cost estimator calls 632 B a hard upper bound for a valid
8 MiB COPY-only program; native framing and the independent raw oracle report
945 B (542 B raw program). Per-frame metadata was not fully included. The
bound patch returns 1,073 B and keeps the old estimate clamp separate so it
does not by itself change candidate ordering. This is not a format change.

The exact oracle was serializing a program solely to obtain the first-use base
order. Removing that work reduces mixed-program allocation from about 2.36 MB
to 173 KB while preserving the exact emitted size. On a 3 MiB one-worker
windowed index case with unknown SHA, fused hashing halves observed source reads
from six to three and removes the position staging slices. Table slots, logical
anchor I/O counters and digest are exact on the exercised cases. Known-SHA
input keeps the same read count. Timings are local and mixed; the material
evidence is deterministic byte and allocation accounting. No engine source on
the branch was edited; variants are supplied as patches.
