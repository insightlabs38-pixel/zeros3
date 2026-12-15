# MA3856: standalone bounded cold CAR table allocation patch
MA3826 independently measured useful allocation savings from both initial
reference reservation and bounded assembly pre-sizing, including a public
wrapped CARv2. Retain the same checked sizes, memory ceilings and
fallback growth, without the lazy-index or fence variants. No format,
cache-policy, limit, metadata-error, or source ordering change.
Re-test exact parsing and original replay plus signed public CARs on
both native Linux builds and race; restamp once and prove exact inverse.
