# MA3056 · Advance the forward bound, hold backward

The exact residual cutoff matched 2,048 native reach controls and
eight framed outputs, including base references and copy layout.
Forward CPU fell 29–56% across six tested shapes, lower in all
seven pairs except one (6/7). Reverse disjoint searches improved
too, but reverse aligned ones regressed 10–13% in the paired
medians. Keep backward unchanged.

Scope is the residual reach kernel on controlled release-byte
inputs, not total optimizer CPU. MA3060 qualifies only the
forward branch with the size floor and an independent stability
oracle. No compression, framing or producer-cache format change.
