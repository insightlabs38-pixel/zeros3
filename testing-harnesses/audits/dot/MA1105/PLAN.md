# MA1105: exact mixed Parquet and ZIP shared-cache pressure (staged)

Compare MA1103 compact serving enabled vs unchanged methods at the same 4 and 8 MiB shared-cache caps. Use verified native ZIP and Parquet archive roots, signed range receipts and type-specific charge counts. This tests cross-kind competition, not a new eviction scheme. Preserve separate A/A controls and race qualification.
