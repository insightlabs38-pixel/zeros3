# DF63 SST review order

1. [MA787](MA787/RESULT.md) is standalone on closed DF63: avoid retaining unused LZ4 read sequence descriptions; preserve exact recipe callers.
2. [MA793](MA793/RESULT.md) applies on exact MA787: bounded short read-only Zstd proof uses explicit units and a smaller buffer, still reconstructs exact compressed bytes, and falls back on rejection.
3. [MA795](MA795/RESULT.md) checks actual representation construction and whole/range replay. Construction allocates less; those replay paths do not call the changed decoders. Recipe and component bytes are identical.

[MA788](MA788/RESULT.md) metadata single walk and [MA791](MA791/RESULT.md) input-size buffer alone did not meet their respective full-path gates. Keep them separate. Per-kind producer hashes are unchanged in qualified parts; when composing unrelated patches regenerate the one source stamp. Do not add component speedups together or infer signed throughput.

## Qualified single patch
[MA799](MA799/RESULT.md) composes MA787, MA793, and the qualified MA796 short-history capacity bound. Apply its single patch directly to pinned DF63. The six race tests and two standalone builds are for the exact combined engine; real workload attribution and individual measurements remain separate.
