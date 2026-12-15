# F41 ideas (outside this audit's scope; not measured here)

- Durable completion records: write the ordered-commit token and per-item outcome into the journal
  atomically with the batch (RIFL), so a lost reply after a restart gets the exact answer instead of
  "outcome unknown". Needs a journal record type, GC by client acknowledgement and a format fence.
- Batched prepare: the remaining 3 requests per key are describe/negotiate; a v3 batch describe and
  negotiate would cut round trips further, but it changes the prepare protocol, not the commit path.
- Journal group commit inside one ordered batch (one publish per batch instead of per item); the 0 ms
  profile shows journal publish near 10% of CPU.
- Persistent alias forks with a split/materialize path (see README break-even model): a format change.
