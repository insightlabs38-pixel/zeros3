# MA3204 · Do not list the authority store to prove one copy or restore

The point-mark walk never consults the inventory map or reports the
global inventory diagnostics. Bypass only that construction for
authAvailable; the same root loads, visited-body closure, presence
and length checks still run. Store-wide Verify/GC retain enumeration.

| Layout / unrelated authority records | Allocated bytes | Proof CPU | Proof elapsed |
|---|---:|---:|---:|
| Grouped / 64 | 0.850× | 0.719× | 0.721× |
| Grouped / 512 | 0.418× | 0.561× | 0.507× |
| Legacy / 64 | 0.757× | 0.480× | 0.483× |
| Legacy / 512 | 0.357× | 0.187× | 0.184× |

Medians of four matched method-level proof pairs per layout/count.
The empty-inventory control was essentially flat in allocation and
had mixed timings. With 512 unrelated records, each stock round
enumerated 9,234 rows for 18 proofs versus zero after treatment.
The same real curl body matched all 48 signed Copy/Get checks;
standard body-only Copy/Restore and broken closure checks also
passed in ordinary and race lanes. The timing excludes the signed
copy's journal/manifest commit; MA3208 measures that independently.
MA3207 qualifies a clean constructor-only patch.
