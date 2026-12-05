# Next: MA47 authority sketch, piece assembly and proof staging
Resume contiguous source at DF39 row 82955. Recheck latest closed source first, and reconcile any DF40 movement in definitions before freezing boundaries. A bounded slice through authProve/read timing, authIdxCache and the first migration admission stages covers multiple independent costs without repeating LR32 hash behavior.

- Inspect authSketch and authSketchAt separately for tiny-set update churn, duplicate hashes, repeated samples and read amplification. Any optimization must preserve the ordered sketch exactly and must not create weaker base selection.
- Trace authPieceEnds/authWritePieces and authCandidateOverlay/authProveWithOutput for avoidable prevalidation copies, growth, and output scratch retention. This is separate from MA46's full-Verify buffer and prior DF17 read-cost memoization. Keep all physical verification, namespace leases, context cancellation and record/read timing effects exact.
- Pricing miss coalescing in MA46-IDEA-01 and actual writer widths from MA45-IDEA-01 are independent follow-ups if scope or measurements justify them. Do not change development or Duet branches.
