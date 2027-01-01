# DF248 ideas (beyond the mission)
- SIMD kernels once Go's `simd` package leaves GOEXPERIMENT: eight float64 sums are one AVX-512 or two AVX2 registers, so the bits stay.
- A lower bound from the first elements in float32 or bytes, then exact on the rest: it would give cosine and ip an early stop (with norms of the tails).
- Blocks of bf16 or float16 where every element has that form (models that emit them): one more exact coding.
- A second, key-only digest list per block so that rows need not carry 32 bytes each.
