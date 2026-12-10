# MA1066: qualified zero-copy identity and in-place residual output

Clean patch on integrated DF65/66 097a411. Borrow immutable same-dtype identity predictions only where private callers consume them read-only. Fused residual apply writes exact final bounds directly, including two-byte narrowed key residuals widened into F32. Same proof and SHA-256; no changed format or predictor choice.

- Native full Pythia container fingerprints matched four previously verified stock receipts, full file and range reconstruction matched, and narrow controls matched exact special values. Five focused and three race-enabled cases passed including cross-format aliases. Standalone Linux amd64 and arm64 builds passed.
- MA1063 measured ~85 MB less allocated on each later F16 whole-window encoding setting (about 20%); this mainly removes repeated transient identity/output buffers. Early, mostly direct-coded controls gained little. Wall timing was mixed.
- User-visible output still goes through its own supplied destination; no mutable output or new shared cache alias. Keep independent of NRC runtime and prepared-candidate retention.
