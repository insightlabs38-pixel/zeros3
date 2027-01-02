# DF269 state

- Status: ACTIVE. Contributor slot 2 of DF268-DF271; DF271 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df269-3113a0092385. Lease claimed 2027-01-02T12:02:31Z, expires 2027-01-02T16:02:31Z.
- Baseline pin: research/next cd62e7e792a79ee058d6b00142d87c5ba508c3fa (DF264_COMPLETE DF265_COMPLETE DF266_COMPLETE DF267_COMPLETE DF264_DF265_DF266_DF267_INTEGRATED, all leases released),
  engine blob 08ae5dfe8dfbe46c8d827c5d97676c5ae8282722. Gates there (DF267 raw/gate.txt): fast PASS 217 s, authority PASS 1149 s. Launched 2027-01-02 (America/New_York), within EX-2026-12-22-01.
- Predecessor slot DF265: recovered by this session after its lease ran out, DF265_READY a255160e, integrated in the pin.

## Selected scope (section 16zz31; 16zz30, 16zz32, 16zz33 are left to DF268, DF270, DF271)
1. Path indexes of documents, derived collections as those of 16zz7 (its runs, folds, steps, binding): a posting for every way through the arrays of a declared path set, with values of any type in one order, and the places of the elements;
   or for every scalar below a path, the path spelled out in the key.
2. Queries by path: same element or independent, null, missing, empty arrays; candidates from postings that are intersected at the element where they have to meet; the exact evaluator judges every document that is read.
3. Order by a path, each document once; scan where no index answers for the generation.
Baseline: a scan with the exact evaluator. Invariant: the same documents in the same order as that scan. Independent: a model in the tests that shares no code, MongoDB 8 on real corpora.
Adapter: JSON records of 16zz4 here; DF268's documents by one function that gives a node for a row (pathFormats).

## Progress
- Claimed. A model of layouts made while waiting (code/model.py): a dictionary of paths saves 1 to 3% once keys are front-coded, so none.
