# MA4286: factor two copies in production ZN7 predicted NRC rebuild

When a non-narrow predicted NRC window reconstructs ordinary floating
point words, the incumbent decodes residuals, allocates a full-size
reconstruction, then immediately copies it to the caller's scratch.
Test writing inverted residual values into that exact-sized caller
scratch and keeping the established verification afterward. Separately,
an identity prediction with a same-dtype exact-sized base can use the
immutable base words without allocating and copying a predictor. No
aliased input is mutated. Preserve FPE, raw, opaque, copy, narrow,
affine/low-rank, quant, and legacy plane behavior.

Factor stock, into-only, view-only, and both in one isolated package.
Compare exact output and errors over F32/F16/BF16, real pinned model
slices, bit-pattern edges, and near-invalid lengths. Replay exact
frozen native signed bodies at 4/128/512 KiB and whole. Log the actual
NRC / narrowing / predictor composition before any recommendation.
Keep reader scratch/verification unchanged. Treat this stage as an
instrumented experiment; cross-qualify the useful standalone result.
