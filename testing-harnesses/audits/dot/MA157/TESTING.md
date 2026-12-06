# MA157 qualification

- Actual local and shaped loopback native dictionaries were decoded
  only once per single-key burst. Verify raw content and model
  ownership, same-digest different-pack isolation, and retry after
  restoring an unavailable fixture pack.
- Five targeted native tests passed on the selected source; these
  include DF23 remote spans, DF33 independent authenticated index
  reads and dictionary lifecycle, plus all four existing dictionary
  and block integrity refusal subtests.
- Three race tests passed in 11.762 s. Vet, standalone build, and
  exact reapply passed. No full-suite or real cloud test claim.
- Source SHA-256:
  180f30ace64e1e4c36b94f4fee6da9fe7ebeb9a81523c0e848aef1ee480f8c90.
