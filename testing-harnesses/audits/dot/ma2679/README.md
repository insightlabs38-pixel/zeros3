# MA2679: recycle the verified copies held for possible import repair

DF90 must hold a private copy of each incoming record while checking an
existing stored chunk: the reader's slot is ephemeral, and repair needs
known-good bytes if the stored copy cannot be read. Keep that ownership
and every proof. Recycle finished copies inside the same import using a
four-slot pool, allocated only when it first sees a reused chunk.

Verified repeated full-import allocation medians (five native runs):
- Raw bundle: 57.29 → 49.09 MB allocated per replay.
- Mixed compressed bundle: 56.64 → 50.52 MB.
- Local median wall time was 26.5 → 25.2 ms raw and about 30.1 ms
  either way compressed. This is an allocation result, not a general
  peak-memory or throughput claim.

Packed and loose replay both reused all 242 chunks with identical
results, no imported/repaired chunks on the healthy controls, and
exact deep verification afterward. The existing successful repair,
missing-only pack import, and combined snapshot/bundle lifecycle are
exercised independently. No buffer is borrowed past a record callback,
no reuse proof is skipped, and there is no format change.

Base integrated DF89/DF90 `fdb3c553890488ad1c9da2f38c94a96513e60944`.
The supplied patch and same-source clone comparator are independent of
the other bundle-buffer and restore-memory candidates.

Four focused and four race groups passed. The proof queue retains a copy
until its worker is finished; reuse of a buffer cannot affect a prior
repair. Each new import starts with an empty pool.
