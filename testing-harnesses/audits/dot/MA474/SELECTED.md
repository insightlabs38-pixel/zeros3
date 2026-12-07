# MA474: select bounded Parquet column pre-sizing

The existing recipe parser could grow three arrays repeatedly even though the header already declared the column count. For widths greater than 32, reserve only when the remaining recipe has enough wire bytes for the stated minimum. All format verification, member checks, page order and narrow allocation path remain unchanged. The patch does not need a derived cache and does not retain data after the read.

[Measured uncached](ALLOCATIONS.md): allocated bytes per native 4 KiB range decreased 135,840→109,936 at 128 columns (19.1%) and 894,816→678,576 at 1,024 (24.2%), while the 16-column allocation was unchanged. Observed medians improved in the two wider synthetic cases; no engine-wide latency claim. Both baseline and candidate passed the missing parallel control once its fixture link was restored.

Selected atop MA465-RAW on DF49 as SHA-256 0b883fbdf38b60e9d0c49a673e9d303e61026d74556301138a97e7655cb75ab6. All seven focused native tests passed, covering authentic codec producers, held-out dictionary variants, wide physical and in-memory byte checks, original parallel Brotli/LZ4, and existing producer identity. All six targeted race tests passed (30.236s); vet and one-file standalone build passed. [Exact selected chain](../reproduce/DF49_CHAIN.tsv). Does not select MA471 or other cache candidates.
