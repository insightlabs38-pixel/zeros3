# Follow-ons

- Use the leaf mode rather than the duplicate whole-root mode first.
  Keep parsing and serialized caches local to one call, with fixed
  byte and entry caps, plus a complete native membership/read proof.
- Reuse a page buffer only when its parsed bytes are already retained
  under the same digest and freshly verified. Cold calls require
  independent source storage for decoded page lifetimes.
- Where storage is remote/cold, measure the still-unreduced traffic
  before considering a separate physical-read optimization.
