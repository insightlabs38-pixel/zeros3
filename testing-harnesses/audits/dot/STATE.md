# ZeroS3 Dot research state

- MA82 EFFECTIVE at closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b, contiguous 118534–120288. Remove duplicate LZ4 frame data, stream independent checksum, reuse one block buffer, and retain exact history/match proof. 35 identical frame recipes, 154 real compressed blocks, eight signed post-reclaim reads, native producer tests, four race checks and standalone/build vet pass.
- Next MA83 begins at DF40 120289 in linked LZ4 predictor and recipe code, per MA82/NEXT.md; move only to an explicitly closed newer pin.
- LR49 PARTIAL fc281ae5e9ac8311878f0ef5388e8aa3a4d0d9eb and MA81 EFFECTIVE 69c5ef7d838be6ad88e7f15a3e5b9b8b26bf6e22. Only audit/dot.
