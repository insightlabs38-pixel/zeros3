# MA466: selected after forward native Parquet proof
Apply the inferred dictionary index reuse patch to the prior selected 0d69ece0beb2c0d2e8d69f45fa8becda518a4a2629606f4eb250e052e66840c0 overlay. Result SHA-256 `de3969ade65d8f0078831c3d54578b039af57363a6c0d5c30521f93d4e2e10c8`. This does not touch explicit dictionaries or the stored format.

Six focused top-level tests passed (6.901s): official ALP exact fallback; actual producer page/seam replay; exact inferred maps; independent DuckDB/row-group whole and sparse checks; producer identity; parallel Parquet ranges. The complete four-test targeted race run passed (24.317s), including parallel Brotli/LZ4 and dictionary cases. Vet and native standalone one-file build pass. For the forward receipt use the union of MA465's initial cases and MA466's [held-out fixture helper](heldout-fixture-helper.go.txt), plus the exact LR245 files and the original Parquet tests.

[Held-out performance](HOLDOUT.md) establishes allocation savings mainly in dictionary-heavy files, not a guarantee of latency improvement on other workloads. [Selected chain](../reproduce/DF49_CHAIN.tsv) applies only on the audit branch and scratch qualification.
