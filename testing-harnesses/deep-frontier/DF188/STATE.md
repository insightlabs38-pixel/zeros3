# DF188 state

- Status: ACTIVE. Contributor slot 1 of group DF188/DF189/DF190/DF191. DF191 integrates, qualifies and publishes.
- Owner token: df188-be5823223386. Lease until 2026-12-25T14:51:13Z.
- Baseline pin: research/next bf6bbafe2f3f4a64895639abbf55a23ae186c085 (DF184_COMPLETE DF185_COMPLETE DF186_COMPLETE DF187_COMPLETE
  DF184_DF185_DF186_DF187_INTEGRATED, all leases released), engine blob 3ffafc0f1eff5536af3eed923a7f96b7bd604fae.
- Predecessor slot DF184: READY 3c9fb1dc, lease released, merged in the pin. No recovery needed.
- **Selected:** one durable, conditional, all-or-none change of many object keys (put, copy, move, delete; keys and prefixes), with an operation receipt.
  On the pin a commit group shares a barrier but its members stand alone: no two keys change together, a prefix rename is N copies and N deletes with every
  intermediate state visible, and nothing repeats it safely.
- Compared and not taken: page-sharing namespace checkpoints (rewrite is already amortized to about one byte per journal byte by nsDebtDue below about 4 million
  rows, only helps with key locality); marks that count list nodes (DF145's idea; maintenance CPU only, DF190's side); journal bytes (DF144 took them).
- Baseline to beat: CopyObject + DeleteObjects by the pin's server; `sync`/`replicate` of a prefix. Invariant: every reader, crash cut, replay, fold,
  checkpoint and shared open sees the state before or after, never between; retained versions are those of the single operations.
- Seam: journal record type 14 (groups of part frames; expanded to ordinary records for every consumer), store feature `objecttxn`, section 16zq,
  endpoint `/_zeros3/v1/transaction`, commands `transaction` and `rename`. No locator, pack, placement or recovery code is touched.
