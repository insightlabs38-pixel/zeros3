# DF245 state

- Status: **DF245_READY**. Report: README.md. Contributor slot 2 of DF244-DF247; DF247 integrates, qualifies and publishes.
- Owner token: df245-5b09c9e4703f. Lease claimed 2027-01-01T02:08:16Z, RELEASED with this READY checkpoint; no renewal follows.
- Baseline pin: research/next fb8fe5649107d1bd2f06633dc3c3a3bb07aae2e5 (DF240-DF243 COMPLETE and INTEGRATED, all leases released),
  engine blob 6f5741f0. Gates there (DF243 raw/gate.txt): fast PASS 276 s; authority FAIL on one fixture race, then a focused correction.
- Predecessor slot DF241: DF241_READY e8f3b049, lease released, integrated in the pin. No recovery needed.

## Selection (section 16zz7, `zeros3 records index`)
- Compared: (a) postings below a reserved prefix of the source's own map: changes Contents, rejected; (b) a new root kind: about 20
  hooks (reach, usage, archives, owners, captures, lifecycle) and a second participant kind for DF246; (c) a derived record collection
  whose rows are the definition, the binding and the postings. Selected (c): archives, owners, captures, retention and DF246's records
  participant take it as it is.
- Invariant: an index generation answers only for a source whose Contents equal those it was made from; its root commits to binding and
  postings together; incomplete coverage is never readable; an ordinary batch on it makes it no index.
- Writes: sorted delta runs inside the same map, merged by size, folded into the base postings; price against direct COW edits.

## Seam (for DF244, DF246, DF247)
- Extractor interface: (key, value) -> typed scalars in three states (missing < null < value); JSON objects on the pin, DF244's rows plug in.
- Writer gives the RecordBatch of an index generation from the source's old and new rows and the new source root, for one decision (DF246).

## Done
- Candidate source commit dbc9bb04b. Nothing of the selected scope is open. For the integrator: README.md, "For DF247".
- Left to DF247: gates, producer sums, costs of the 11 new tests (times in raw/tests.txt), the typed format and the transaction's use of idxFollow.
