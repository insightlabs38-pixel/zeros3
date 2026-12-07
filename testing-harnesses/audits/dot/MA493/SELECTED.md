# MA493 selected for the DF50 audit overlay
**EFFECTIVE, workload-scoped.** This is the exact single-slot header memo patch, based only on MA479. It changes no persistent bytes, writer policy, input limits or lifetime beyond the parsed recipe. It is not a write to the live development branch and requires ordinary merge qualification there.

* DuckDB real uncompressed 561: CPU down 33.5–44.4% for both ordinary-GC process pairs; 128 plain down 17.4–22.2%. Narrow and Zstd measurements did not yield a dependable gain. [MA493](MEASURED.md).
* Independent PyArrow four-group data: 1,024 plain V2 down 10.6–22.9% ordinary, and 28.9–29.2% no-GC. CPU mixed on individual V1 and compressed process pairs before the same-binary control. [MA495](../MA495/RESULT.md).
* In the four single-CPU triplets, 1,024 V2 ordinary improves in all four (median −19.3% vs same-binary alias median −0.8%), V1 median −11.7% vs +1.3%; the Snappy control is flat. [MA496](../MA496/RESULT.md).
* Seventeen exactly identical serialized recipe hashes; focused normal tests, targeted race 24.078s, vet and standalone Go 1.27 build. Dedicated scope shares exactly one parsed header across 1,024 contiguous identical header bytes; original raw segment bytes and distinct offsets still preserved. Native scratch-store proofs reconstruct every measured range, and all selected overlay source hashes are in [the chain](../reproduce/DF50_CHAIN.tsv).

No cohort-wide media or network latency assertion. No default cache, no lossy output, and no special cases added to the format. Do not stack the unrelated optional-layout trials on this source without fresh combination tests.
