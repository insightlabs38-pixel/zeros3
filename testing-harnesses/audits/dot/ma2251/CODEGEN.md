# AMD64 code generation note
The official [Go SSA backend](https://go.dev/src/cmd/compile/internal/ssa/README)
can remove checks that it proves are redundant. We counted emitted call sites
from the actual Go 1.27.0 test binary, not speculative Go source costs. The two
unfused symbols have 4 + 0 static bounds panic sites; the fused block has 5.
The fused block has 265 instructions versus 167 + 107 in the two full
symbols, and still calls the original bottom-k helper for its edge paths.

Those static counts include prologues, cold paths, fallback and loop exits.
They do not say which path is dynamically hot, how many checks are executed,
or explain the 14–22% measured regression by themselves. The repeatable
native timing remains the rejection criterion. The independent dense-level
test passed identically for both kernels.
