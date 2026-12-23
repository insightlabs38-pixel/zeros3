# F45: per-record selective scientific value transform pricing

Independent owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e`. Follow-through to [unit 108](../108-scientific-array-transform/README.md), which pinned six real scientific array panels and selected one transform per family on its earlier time panel. Implement a distinct exact test recipe containing the mode per independently decodable record, compare four actual native physical pack arms (raw, fixed dev-selected, cheap screen, and exact two-option oracle), deduplicating unique component identities and paying every serialized recipe byte.

The cheap screen uses the engine's current packPriceLen on a 4 KiB prefix of the record and the same prefix transformed using the previously chosen mode. It triggers the full native pair trial only when the cheap estimate favors transformation. The full trial compares the actual native coded data and retains raw unless the candidate pays at least 1%/16-byte margin and mode byte. The oracle tries the same preselected transform for every object record. Both use actual native static-enabled pack encoding, physical verification, parsed recipe, exact whole and 64 actual selected native record range read controls. No new dtype inference, format or engine integration.

| Holdout | Raw | Fixed dev choice | Cheap screen | Exact full trial |
|---|---:|---:|---:|---:|
| ERSSTv5 | 2,218,418 | 1,927,177 (−13.13%) | 2,037,534 (−8.15%) | 1,927,177 (−13.13%) |
| NCEP | 2,402,884 | 2,146,510 (−10.67%) | 2,146,510 (−10.67%) | 2,146,510 (−10.67%) |
| RASM | 1,847,770 | 1,818,718 (−1.57%) | 1,813,040 (−1.88%) | 1,795,559 (−2.83%) |

Combined holdout savings over raw: fixed transform about 8.91%, cheap screen about 7.29%, exact pair trial about 9.27%. Fixed dev selections already achieved exact-trial bytes for ERSST and NCEP (all transformed). The cheap screen misses 25 of 64 profitable ERSST holdout records, retaining only 8.15% gain; NCEP retains every selected record; RASM retains 18/64 candidates, recovering a modest improvement from skipping unfavorable records. Full exact trial needs to code the raw and transformed streams, which materially increases encoding costs and provides only ~23KB additional combined holdout savings over fixed selection.

CPU observations are noisy. In ERSST holdout, raw/fixed/screen/oracle encode CPU 338/545/1078/823 ms. NCEP 436/547/961/968 ms. RASM 530/424/376/550 ms, with a noisy baseline. The screen engages additional prefix compression work, so it is not inherently cheaper even with fewer full trials. Full and range exactness pass for all 24 arms; native decoded-record reads preserve the original per-block and whole identities. No universal latency or performance claim.

## Disposition

Held. A per-array fixed, explicitly typed transform gives most of the storage advantage on these actual holdouts. Cheap prefix screening as tested is not effective across datasets; a better feature predictor would need to avoid double compression and price multi-record variance from the full array. Keep rep-level typed semantics, exact raw fallback and distinct container replay contract, not an unconditional new default. Results support further native array representation work but do not establish a pack-format change. Retain exact 108 acquisition and both test sources; set ZEROS3_ARRAY108_ROOT and run TestBacklogArray110. No cumulative work.
