# LR93 qualification

- 124 direct parity cells: four real corpora and four synthetic
  families across six record counts and five budgets. Exact candidates
  preserved bytes and state on 255/256 record transitions.
- Eight verified selected pack files (four train, four independent
  slices held out) equal their baseline byte-for-byte. Separate
  ordinary measurements exercise 8 selector comparisons per corpus
  and 7 stress rotations per layout/family.
- Seven targeted native tests passed: direct parity, full pack
  holdout, COVER from DF33, native dictionary selection and both
  small/large lifecycle cases, and DF23 recode/offload. Four race
  checks passed in 91.674 s, including direct and actual pack
  parity. Vet and standalone build passed. No full suite claimed.
- Selected engine SHA-256:
  3ce6d5e06301776079b270eb4d535357a46f13f3bf56212ff8867b89f33fcf85.
