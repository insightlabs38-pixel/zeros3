# Price grouped automatic aborts, separate from bucket-delete locks
Expiry already caps at 128 eligible uploads. It currently submits
one durable abort per session. Test bounded groups of 8/16/32 with
existing consecutive journal frames and the existing all-or-error
append path, rechecking membership before journaling. Drop Store.mu
for sync, keep commitMu and existing queue order, apply only after
a confirmed append, and check cancellation at each group boundary.

Require local v1 and J2 tests of strict UTC boundary/scope, 128
cap with 147 inputs, actual barriers, restart, pre-cancel and a
failed second sync with confirmed earlier durable group and retry.
The delay is injected; quantify barriers separately from resulting
time. Grouping changes a cancellation/ack granularity; no default
migration choice or power-loss guarantee is implied.
