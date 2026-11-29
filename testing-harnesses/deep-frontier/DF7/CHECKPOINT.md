# DF7 checkpoint

Status OPEN. Frozen source identities and selected byte-range integrity
are recorded before the first numeric tuning at `a8ba2e3`.
The development history precedes independent BF16 and optimizer panels.

## Evidence

- OLMo's adjacent aligned median exact exponent match was 70.4%,
  versus 21.5% with a row-shifted basis. Sign flips changed from 3.4%
  to roughly 50%. The 23-bit FP32 mantissa was close to 23 bits of
  marginal entropy even where the exponent matched.
- Conditional native NRC beat the tested standalone packed residuals
  at adjacent steps. Beyond 7,000 steps, standalone FPE was smaller
  than the native one-step residual. Integer, field, sparse,
  topology-aware and cadence-aware predictors were all exact.
- The exact bounded closure oracle uses real native CDC, archive and
  ZN7 candidates, including detached sign/exponent or mantissa-prefix
  bases. Partial sources improve post-prune cost over full bases,
  but native standalone archive still wins for the last checkpoint.
- The four-version stock native ZN7 history used 6,246,400 B and
  retained 4,816,896 B after prune. Just one of the two declared
  current bases was referenced by the numeric directory. Verified
  direct migration recovered most retained capacity and cost real
  writes. The test receipts separate staging from pack carry.

## Next

Qualify exact used-basis retention in the native ZN7 writer and
planner. Freeze the methods before reading confirmation numeric
measurements. Compare storage, signed access, write and retirement
costs to stock ZN7 and archive on both independent lineages.
