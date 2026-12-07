# MA495: independent PyArrow confirms the plain-page benefit, with timing variance
Two mirrored process runs per source. All seven Gisette shapes admitted to native Parquet. 16,128 measured range reads exactly match original Parquet, with the same input, representation and recipe SHA receipts across all four processes. PyArrow 22.0.0 separately verifies the generated file values.

| Data / shape | Ordinary CPU pair changes | No-GC CPU pair changes | Ordinary B/op changes |
|---|---:|---:|---:|
| Plain V1 / 1,024 | −31.4%, +38.9% | −21.5%, −14.9% | −3.2%, −3.8% |
| Plain V2 / 1,024 | −22.9%, −10.6% | −29.2%, −28.9% | −3.9%, −4.5% |
| Snappy V2 / 1,024 | −52.9%, −11.8% | −13.9%, +34.0% | +0.7%, +0.3% |
| Plain V2 / 256 | −24.0%, 0.0% | −27.8%, −9.4% | −2.3%, −1.8% |
| Snappy V2 / 256 | −15.5%, +25.8% | −7.0%, −13.2% | ~0%, +0.7% |
| Plain V2 / 64 | −22.2%, −22.8% | −17.0%, +0.5% | −1.6%, −1.2% |
| Snappy V2 / 64 | −22.5%, −0.9% | +34.3%, −26.1% | −1.5%, −0.9% |

One independent shape gives robust 1,024 plain V2 results in both modes and writer guard checks. Large opposite-direction ordinary movements in V1 and a Snappy case warrant a targeted placebo rather than averaging them out. Do not promote yet. [MA496](../MA496/PLAN.md) preserves the native inputs and changes only the scheduling control. [Raw](raw) · [Recompute](code/summarize.py).
