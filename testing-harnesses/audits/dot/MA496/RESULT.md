# MA496: fixed single CPU resolves the 1,024-column plain signal
Four mirrored A/B/C triplets, exact native identities and 27,648 measured range reads (3 labels × 4 processes × 4 shapes × 8 samples × 72). Alias C uses the actual baseline A binary, identical work. Ordinary timings below; [all paired timing ratios including no-GC](raw/paired.tsv).

| Shape | Memo minus baseline, median process ratio | Alias minus baseline, median process ratio |
|---|---:|---:|
| 1,024 plain V1 | −11.7% | +1.3% |
| 1,024 plain V2 | −19.3% | −0.8% |
| 256 Snappy V2 | −1.6% | −3.0% |
| 64 plain V2 | −12.6% | −4.3% |

In ordinary GC all four 1,024 V2 candidate samples are faster (−3.4% to −30.1%), versus positive and negative alias shifts (−9.7% to +11.0%). V1 improves three of four (fourth +0.2%); 64 improves three of four (fourth +0.1%). Snappy 256 has no consistent material loss. No-GC cases retain mixed drift; it is neither a blanket correction nor a benchmark of alternate deployment hardware.
