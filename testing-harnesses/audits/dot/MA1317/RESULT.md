# MA1317: reuse a buffer for live prune frame encoding

Qualified optional add-on to MA1312. The ordered frame grouping and
the owning collector stay shared; only synchronous live application
borrows the bytes.Buffer output. The newline written by the standard
encoder is omitted to preserve exactly the existing JSON payload.
Each borrowed slice remains valid through commit and its fault hooks;
journal replay still uses the original parser and owned wire data.

Six focused groups passed normally and under the Go race detector,
including exact whole journal/reopen, shared/restored roots, the
existing journal replay checks, and the producer identity check.
Both Linux builds passed and producer keys were unchanged. With
zero fuzz, the cumulative patch on pinned DF69/70 and the additive
patch on MA1312 reconstruct identical sources.

MA1316 measured 51–65% fewer allocated bytes for isolated wide/deep
encoding, not end-to-end apply. A separately stamped production
frame-budget receipt compares all three encoding modes on durable
apply before selecting a preferred variant. No default changed.
