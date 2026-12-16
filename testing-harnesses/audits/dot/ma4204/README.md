# MA4204: Parquet footers above 64 KiB change the result

Two pinned DuckDB 1.4.2 outputs, with 136,125 and 178,748 byte native
footers and 192/768 leaves. The writer regenerated both exact digests.
88 native source rows, eight ext4 layouts, matching normal and race.
All 11 ranges per arm plus whole content checked through signed GETs.
Source counters are from separately replaying the native representation,
not device bandwidth or end-to-end latency.

| Cold 64 KiB suffix | Stock | End-16 | End-64 |
|---|---:|---:|---:|
| 192 columns | 400,880 B | 330,683 B / 4 footer pieces | 330,383 B / 1 |
| 768 columns | 487,434 B | 374,720 B / 4 footer pieces | 374,321 B / 1 |

End-64 saves 17.6% and 23.2% source bytes vs unsplit at the scope it
targets with unchanged allocated ext4; both fetch one footer component.
End-16 instead saves about 49 KB vs End-64 for the 4 KiB scope, and costs
one extra 4 KiB ext4 block on the 768-column case. Whole footers consume
roughly the same bytes but three End-64 components or nine/eleven End-16
components versus one stock. Typed page costs differ by less than 0.2%.
This holds both choices non-default until [actual query traces](../lr1012/PLAN.md).
