- Measure whether the same bounded serial provenance pays off on loose data.
  Use length only to size scratch, never as a substitute for whole digest.
- Leave generic CAS and proof semantics alone. Any shared buffer API needs
  explicit borrowed lifetime; GET/cache code must not accidentally retain it.
- Avoid global pooling without a workload demonstrating it improves both
  heap residency and request performance.
