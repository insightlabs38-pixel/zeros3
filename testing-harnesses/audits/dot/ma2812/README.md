# MA2812: singleton-span scratch and timing stability control

Leave the original point and multirow scanners alone. For a
singleton fingerprint span, reuse the caller's scratch only
after seeing a second candidate in the same batch. Keep the
full digest, CRC, binding, retirement and fallback checks.
Compare exact owner, owner placebo, MA2809's broad executable
unchanged, and the narrow candidate in six rotated quads.

All 72 native pack publishes had identical output bytes in
each holdout. Reopen, 18,432 payload references, 864 signed
responses and first-round deep verification were exact.

- Scoped allocation was ~189 KB lower at all-present and ~51 KB
  lower at 30%; broad saved a little more. Fresh mixes were flat.
- The exact same broad/owner executables no longer reproduced
  MA2809's all-new timing loss. Narrow all-present CPU was 1.073×
  in this second comparison, versus broad 0.795× and identical
  owner placebo 1.025×. Short-run CPU rankings are not stable.

Preserve the code and allocation results; do not select either
path by this timing. Increase actual publish work and keep the
same data/checks and placebo before a product recommendation.
