# MA30 active

Start from production CAS verification, its request-local caches and native SQLite/CAR behavior. Hold physical length and content checks, snapshot lifetime, bounded reader openings, all byte identities and persistence fixed. Measure byte-exact scratch improvements separately from speculative read-policy changes. Include positive signed tests and real packed/loose/tier controls.

Review hypotheses: virtual reads allocate a constant span buffer and plan a one-record "prefetch"; completed prefetch cache inserts should not double-account or repeatedly fetch independently cached data; declared lengths must be honored on every ordinary cache hit. Separate CAR and SQLite controls prevent a Concat-only conclusion.
