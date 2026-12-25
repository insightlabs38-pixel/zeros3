# 366: Stable dependency-ready queue for unordered in-place bundles
Owner DF151 exact source41fabe8c60e7769a411d3dde0321347790e42840. Actual native 1MiB real ELF volume and 16/64/128 single-block edited generations, native full and exact delta bundles, original/forward, reverse, deterministic shuffled ordering. Native complete bundle checksums, actual add/index/descriptor checks, all exact native root generation commitments and original last requested root, selected independent full native in-place bodies, actual source deep. Valid delta set without base refused by both. Reference waits on exact root kind/id/generation and commitment (or snapshot descriptor SHA), wakes only when base appears, stable original ordinal order per pass. Native add attempts instrumented both arms; no skipped native proof.
| files/order | stock attempts | ready attempts | stock median checked open | ready median |
|---|---:|---:|---:|---:|
|17 reverse|153|33|23.31ms|8.24ms|
|65 reverse|2145|129|305.85ms|36.50ms|
|129 reverse|8385|257|1933.16ms|58.10ms|
|129 shuffled|4374|256|580.67ms|61.66ms|
|129 forward|129|129|34.47ms|19.52ms|
Three paired rotations actual native files. Reverse checked-open 33.3x wall improvement and 96.9% fewer actual add attempts at129; shuffled 9.4x. Forward no repeated dependency work, timings noisy. Reference separately parses dependency after first base miss; native candidate367 uses exact typed missing dependency from existing parser rather than extra parse. Preserve original precedence/error, snapshot and tree mixed chains and full read tests. No format change, candidate qualification pending.
