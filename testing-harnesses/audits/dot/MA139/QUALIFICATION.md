# Validation receipts

- All 240 four-lane native cells converged on five identical pack IDs with exact record digests and byte charges. All 108 authentic-corpus cells across SQLite, Parquet and Go matched per-asset IDs, verified content and charge. Each cell reopens and verifies records with the ordinary engine decoder.
- Explicit budget, partial read, skip, abort, and no-failure drains repeated three times per native engine variant; raw/cancel-summary.txt.
- Baseline and selected logical variant both passed pipelined repack crash recovery, direct-pack repack and tier rebalance tests, plus the five frozen physical pack classes with identical sizes, IDs and SHA-256. The logs are in raw/native-*.log and raw/id-logical.tsv.
- Selected logical result passed eight repeated race-detector runs of cancellation and full compressed staging (16 top-level passes), ordinary go vet, and standalone standard-library Go 1.27 build.
- The combined unselected lifecycle alternative additionally passed eight repeated race runs of cancellation and many small rows (16 top-level passes) and the ordinary native pipelined-repack/direct-repack tests. Recycle-only remains a four-lane-grid/cancellation artifact rather than independently race-qualified.
