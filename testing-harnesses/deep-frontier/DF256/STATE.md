# DF256 state

- Status: **DF256_ACTIVE**. Contributor slot 1 of DF256-DF259; DF259 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df256-deec4e8a7fde. Lease claimed 2027-01-01T19:40:25Z, expires 2027-01-01T23:40:25Z.
- Baseline pin: research/next f8d58d95c803363251259869a1a9f7b46f3cb175 (DF252_COMPLETE DF253_COMPLETE DF254_COMPLETE DF255_COMPLETE
  DF252_DF253_DF254_DF255_INTEGRATED, all leases released), engine blob 462a6a2a.
  Gates there (DF255 raw/gate.txt): fast PASS 343 s on 1e221a2f; authority first FAIL (fixture of TestDF228Partition), repaired, PASS in full 1399 s on 6a92534d, same engine blob.
- Predecessor slot DF252: DF252_READY b79cfe8c, released, integrated in the pin. No recovery needed.

## Selected scope (section 16zz18)
One batch of typed columns with states, selection and row identity, pulled from two kinds of source: record collections (16zz9's sources) and Parquet files of trees and
Iceberg tables (16ze2, 16zz2), pages decoded as they are needed. Typed expressions with declared rules over it; filter, project, limit; morsels; `zeros3 scan`.
Invariant: the answer, and the row at which an error ends it, do not depend on batch size, workers, pushdown or which encoding a page has.
