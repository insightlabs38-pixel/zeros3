# MA3886: actual pack ReadAt counts behind the dense range trace
Exact native CAR1/CAR2/TAR bytes and identical 18 pack-I/O rows
normal vs race. Physical pack-read bytes reconcile with validated
record intervals. These are local ReadAt calls, not remote GETs.
The generic Runs counter does not describe representation prefetch
here; use actual calls vs records.

| Cold shape | CAR1 calls/records | CAR2 calls/records | TAR calls/records |
|---|---:|---:|---:|
| Small | 3/3 | 3/3 | 2/2 |
| Separated repeated 16 KiB | 128/128 | 129/129 | 128/128 |
| Dense materialized | 66/66 | 66/66 | 64/89 |

Decoded warm output had zero pack reads. Dense materialization used
2.149 MB CAR and 3.889 MB TAR physical bytes. CAR did not combine
the adjacent records observed in MA3866; TAR already transferred
more than one record in some calls. This supports testing a bounded
physical-order prefetch set for dense CAR only, not widening sparse
reads. MA3904 uses the existing same-digest prefetch machinery in
a separate controlled experiment and keeps data emission order.
