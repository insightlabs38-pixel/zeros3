# MA2604: bound speculative authority closure staging

DF88 orders imports but stages four read prefixes concurrently.
Each temporary file can currently approach the 5 GiB protocol
limit; a small scratch disk can fill before the oldest import
finishes. Keep each speculative closure below a separately
bounded staging size; unknown or oversized exports still work
in listing order when their object reaches the queue head. No
request-protocol change or method to recover disk space elsewhere.
Compare exact bodies, import order and stats on real signed
authority peers with the cap forced low; quantify the latency
and extra export-control request tradeoff before selecting this.

Four focused groups and the same four race groups passed. Both
16 MiB and forced-32-byte lookahead caps published the same six
exact objects, five ordered authority imports and 33,414 authority
bytes, with all sync stats matching. This demonstrates deferred
scheduling on a real signed peer, not observed multi-GiB disk
behavior. The code limits speculative bytes by Content-Length
and a read bound; an ordered oversized object still uses the
normal maximum. It may cost a further control/export attempt
for a large or unframed response; larger native latency and
disk holdouts are still needed before recommending it by default.
