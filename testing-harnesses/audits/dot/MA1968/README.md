# MA1968: Qualify plan-bounded scratch for both bundle verifiers

Use the verified maximum chunk length when the first payload
arrives, and allocate decoded scratch only when necessary.
Base-reference-only deltas need neither buffer. Keep the
original 1 MiB reader, exact length checks, chunk SHA, whole
bundle SHA, and EOF checks. Diagnostics format only on failure.

[MA1961](../MA1961/) measured 0.4–0.65 MB fewer allocated
bytes in normal full-bundle fixtures without extra reader calls.
Eight focused tests, seven race tests, and both Linux builds
passed. The targeted test imports a genuinely mixed compressed
and raw bundle, then imports a zero-payload delta and restores
every byte. Arm64 was cross-compiled. Producer sums unchanged.
