# MA4782: pass the already parsed LIST query from dispatch

No canonical/signature change. Dispatch already parses the raw query
for multipart and unsupported parameters. Reuse those values and the
exact parse error for LIST only, keeping the raw wrapper for independent
callers. Compare signed API replies for zero/small pages, delimiter,
duplicate options, bad encodings/limits/tokens and multipart precedence.
Rotate stock/reuse/stock and preserve bad-percent parse behavior.
Ordinary/race; do not infer payoff for auth or unrelated operations.
