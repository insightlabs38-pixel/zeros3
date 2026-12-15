# DF106 ideas (future research only)

- **Negative authority lookups.** A CDC-served GET pays about 2.4 µs (3 syscalls) to learn there is no record
  (raw/negative-lookup.txt). Caching that answer safely needs a publication generation that every writer process
  advances (loose record files are still how records are published) and readers can check in one load. Only with
  that contract could the answer be scoped to a generation.
- **Exact read pricing of in-place uncoded frames.** The read model charges whole frame payloads, and `execRaw` reads
  only the header and requested pieces. Pricing that exactly needs non-contiguous units, which changes the plan
  cache format. Worth it only if selected envelopes start carrying long uncoded frames; the authentic families
  have none.
- **Seekable coded literals.** RFC 3284 keeps a window's data, instructions and addresses in separate sections. A
  frame mode that stores long incompressible literals raw beside a coded instruction stream would let ranged reads
  of mixed frames skip inflating literal bytes. That is a format evolution: fence it and measure storage first.
