# Beyond this mission

- Seal a running server in place: drain writers, write the record and keep serving reads from the same process. This would remove
  both restarts (about 40 ms of read outage each run). It needs a downgrade of a live owner to a reader.
- An incremental journal prefix: ship the sealed journal history in `prepare` once DF40's sealed segments name their content. Only
  worth it for stores whose journal is large next to their packs.
- Two independent hosts: the same records work, but the commit must reach an authority both hosts can read. DF38's registry with
  conditional writes is the obvious one. It needs real two-host evidence before any claim.
