# MA1125: checked six-recipe portfolio at 4 MiB

**Qualified for audit reuse, not a selected default.** The [incremental patch](mixed-wrapper-and-sst-after-ma1117.patch) applies at zero fuzz to the exact MA1117 source over historical DF65/66 and reconstructs the byte-identical tested source. It adds the complete SST parse-once/compact serving path and extends conservative large-wrapper geometry charging from Parquet to SST. It leaves FIFO, shared and per-entry caps, portable formats, ordinary small wrappers, and Verify semantics unchanged. Do not apply alongside MA1112 or MA1120: this patch already contains them.

Normal and race each checked 72 signed 4 KiB responses against the six source files, found all six typed recipes and all six wrappers resident, and passed Verify bypass and strict producer identity. Charged residency at 4 MiB: 977,208 B Parquet typed, 1,635,776 B SST typed, and 1,258,832 B wrappers, total 3,871,816 B. All three Parquet files and narrow LZ4HC matched the earlier hashes; both wide SSTs are fresh same-generator fixtures with their own [pins](raw/input-pins.txt).

The clean patch establishes correctness/residency, not a timing claim. See [MA1118](../MA1118/RESULT.md) for the separate measured comparison. That workload did not force manifest-root competition. Keep the [latest-pin holdout](../MA1128/PLAN.md) separate.
