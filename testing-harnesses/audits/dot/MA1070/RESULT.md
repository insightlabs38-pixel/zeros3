# MA1070: exact Brotli decode pilot

Pinned integrated DF65/66 engine `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`, Go 1.27. Six valid shapes at three producer qualities passed plain-output and trace equivalence. The timed pilot used six 512 KiB shapes. Run script, input receipts and raw repeats are preserved.

- Word refill was ~7–14% faster on several inputs but slower on text; the duplicate unchanged modes differed by 10% on text and 32% on periodic, so small effects are not resolved.
- Bulk valid overlapping COPY helped periodic (0.24× time) and text (0.46×). The ranged control allocated 2.72 MiB vs 2.48 MiB and the full combined variant ran 1.59×. Run order is not randomized; large effects warrant a paired traced-path test, not a general throughput claim.
- Omitting unused commands helped the plain Git pilot, but the product Parquet analyzer asks for the full trace. It is not an independent production win. MA1071 checks a guarded native use.
- No format or default recommendation. Exact trace, storage-path timing and representative fallback are separate gates.
