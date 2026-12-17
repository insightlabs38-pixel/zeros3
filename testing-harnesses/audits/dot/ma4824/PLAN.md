# MA4824 candidate gate: bounded wire encoding without a format change

Conditional on MA4820 proving a real allocation/elapsed tradeoff.
The present handler already validates the entire on-disk descriptor
before it emits snapshot show JSON. Leave that validation and the
complete-row materialization untouched. Consider only avoiding the
fully marshaled output copy for wide replies; keep small replies
on the original response path.

Marshal the summary before setting success headers; primitive
typed rows must not introduce a late application encoding error.
Preserve exact compact JSON bytes, escaping, omitted entries,
ordered body and content type. Closing a transport can still
produce an incomplete response; prove the client publishes
nothing until complete valid input exactly as before. Hold any
coupling to a new streaming *client* or paged wire format.

Test real signed HTTP/TLS snapshots including legacy/paged,
Unicode/escaping, empty/short/large inventories, and aborted
writers, with server versus client allocation measured separately.
Only propose a guard if a meaningful runtime win survives without
a whole-server latency regression. Do not stack with the compact
restore-client or mapping producer stamps.
