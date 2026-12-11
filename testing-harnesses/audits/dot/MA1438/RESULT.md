# MA1438: size stratification does not make raw sampling a capacity bound

The exact default encoder savings from 13,301 live records reconcile to all 12 real offline rewrites, byte for byte after removing the 28-byte-per-record V1-to-V2 framing difference. Physical block allocation remains a separate measurement. A hard payload cap also is not the same as the current soft stop: the stock replay's median consumed payload was 149–168 kB per shape at a nominal 128 KiB; the maximum was 259,658 bytes.

| Sampling replay | Coverage | Median absolute output error | 1st-percentile output error |
|---|---:|---:|---:|
| Stock-shaped, 128 KiB soft | 6,144/6,144 | 14.63% | −63.39% |
| Stock-shaped, 128 KiB hard | 6,144/6,144 | 19.52% | −67.49% |
| Fixed quota by size, 128 KiB hard | 0/6,144 | — | — |
| Stock-shaped, 256 KiB hard | 6,144/6,144 | 11.61% | −51.83% |
| Fixed quota by size, 256 KiB hard | 6,144/6,144 | 22.55% | −55.33% |
| Stock-shaped, 1 MiB hard | 6,144/6,144 | 7.96% | −35.80% |
| Fixed quota by size, 1 MiB hard | 6,144/6,144 | 7.13% | −31.39% |

One large actual record can consume almost all of a 128 KiB allowance before accounting for other size cohorts. Reserving the worst case per draw forces an abstention in every tested pack at that cap. At 1 MiB the fixed design helps modestly but its one-sided 99% distribution-free radius is still 32.7–36.9 points of the **logical** byte total. Exact per-record savings could be credited without extrapolation under verified equivalent encoding/framing, but a 128 KiB payload probe cannot earn more than 128 KiB in direct credit. Nothing here justifies changing the capacity floor or default sampler.

[Method](METHOD.md) · [Native rewrite receipts](focused.log) · [Model output](model.log) · [Replay inputs](record-sizes.tar.gz.b64)
