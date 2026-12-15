# MA3420: price bounded scan roster reservation without changing verification

MA3407 found segment scanning remained a major warm-open cost.
Measure stock scan allocation on genuine segment files, then replay
the verified entry roster through Go append growth. Compare a capped
capacity hint after 64 actually verified records on tiny,
alternating and two opposite size-skew controls. No engine behavior
changes: the forecast is a memory model, not a layout detector.
The final capacity matters as well as total allocated bytes. Don't
trade normal retained memory or malformed/truncated validation for
a favorable single-case estimate.
