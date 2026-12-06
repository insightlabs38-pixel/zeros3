# MA153 candidate: compact tier-target representations

The rebalance scanner repeatedly encodes a 32-byte chunk digest into 64
hex characters for tierTargets.of, while root traversal begins with existing
hex chunk references. Compare old hex-key map, a binary-key build from
root observations, then an exact one-time or hybrid projection only if
their measured setup/memory and query amortization justify it. Root tier
minimum, mask union, absent/dead keys, and reports must remain identical.
Malformed refs may be normalized only if the existing root validation
already excludes them; do not weaken fallback, errors or proof semantics.

Separate builder, success/miss/Zipf query timing and retained memory.
Use real many-version histories with highly shared references and distinct
keys, plus exact end-to-end rebalance/online plan timing and dry-run report
parity. No round-trip hex allocation in packed lookup or binary side table
unless a native string caller needs it; account for those caller costs and
transient peak bytes, not only idealised map sizes. Keep a simple unchanged
control for small/one-pass cases and reject new defaults if no native gain.
