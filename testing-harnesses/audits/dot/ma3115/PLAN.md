# MA3115 · Applied comparison for the entire write-path portfolio

After MA3109 passes, compare the exact DF94 owner with the exact
portfolio plus a stock/stock control. Reuse the MA3086 cadence and
identical fixtures, so actual signed deletes durably publish in both
split and unit modes. Add at least one small, ordinary-key control
and one concurrent mixed DELETE+GET lane. Keep checks to successful
ordinary operations; no failed oversized benchmark is included.

Keep source state, Go version, architecture, client count, data,
cache policy, and spawned binary order paired. Check exact wire
bytes, frame counts, history, and archived bodies after reopen.
Report allocated bytes and allocations separately from latency,
wall CPU, and queue retention. A lower allocation count alone is
not an end-to-end throughput claim.
