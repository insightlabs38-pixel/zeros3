# LR1146: price completed namespace replies separately from durability

DF121 retains one in-memory typed completion reply per run, up to 256 runs,
for current-epoch recovery. [RIFL, SOSP 2015](https://web.stanford.edu/~ouster/cgi-bin/papers/rifl.pdf)
separates completion-record durability, rendezvous and reclamation. [FoundationDB
Automatic Idempotency](https://apple.github.io/foundationdb/automatic-idempotency.html)
documents an experimental transactional option that still reports ambiguity under
specific conditions. Neither justifies claiming cross-restart exactly-once in
DF121 or attaching a new durability write to every batch.

The [hosted model](model.js) matches canonical ASCII fixture wire in all 40
controls and prices retained reply bytes separately. At 512 results and
36-byte version IDs, typed/wire/packed-column bytes are 63,568/47,170/25,680
(all done), 63,568/55,874/25,680 (unchanged), and 45,712/9,970/1,376 (mostly
skips). With 70-byte IDs, unchanged is 80,976/73,282/43,088. The modeled
column layout is only an accounting and round-trip control, not a production
codec. This omits allocator size classes, field ownership, request lifetime
overlap and result caching time. No RSS, latency, crash, or throughput claim.

Native experiment to justify an implementation: retain exact existing JSON
bytes (no new codec) only after completion, compare actual heap of initial and
idle periods, and run the existing signed retry controls without altering
admission, retention, or restart semantics. Include wide success, error-rich,
sparse and narrow results; if ordinary successful requests are neutral or
worse, hold the patch. Portable exact bytes must include escaping controls not
covered by this ASCII model.
