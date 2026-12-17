# DF91 ideas

- **Cross-process authority generation.** Every GET miss pays per-content freshness syscalls (raw/n50k.g*: loose
  miss 4-7 us, grouped ~3 us) because nothing durable says "no record changed since". A store-wide record
  generation bumped by every publisher would let a resident negative set answer misses; it is a new durable
  cross-process contract (all writers, crash ordering, old builds), beyond a record-layout frontier.
