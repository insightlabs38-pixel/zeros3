# MA169 next: bounded native grouping of queued J2 part commits

Prototype a scratch-only opt-in inside the current commit queue. Group
only already-queued, contiguous eligible part commits under existing
commit lock. Preserve terminal/non-part fences, no added timer, no new
format, bounded bytes/rows and original ack after durable append/apply.
Test invalid siblings, same-part order, signed listing/complete/abort,
whole-group sync failure and replay. Benchmark ambient and shaped flush
separately before selecting any candidate. Do not enable by default.
