# MA158 qualification

- Actual warm native hit: baseline 1 allocation/operation, selected 0.
  Hold test retains the same verified bytes and current cache state.
- Five native tests passed on the selected source: warm allocation,
  prior concurrency/retry test, DF23 remote spans, DF33 lifecycle
  and DF33 independently verified remote index dictionary proof.
- Three passed under race detection in 11.908 s, plus vet and
  standalone checked. No full-suite claim.
- Both virtual experiments verified native range and whole output;
  exact stream/block parity, not a warm latency guarantee. Deliberately
  excluded from the preferred patch.
- Selected source:
  636742b5159f166d0b3490cc98ac2d782c22b992f910b1ea0fa0e60e4ab149d8.
