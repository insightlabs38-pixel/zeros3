# MA146 exact qualification
- Go 1.27.0 linux/amd64. Exact selected-source hash and patch fingerprint in raw/isolated-cold-hashes.txt; unit tools/variants preserve earlier results separately.
- Ten focused ordinary passes, seven targeted race passes, no warnings. Cases include deliberate damage in a private hinted buffer and regular re-read, stale pack snapshots, returning-byte ownership, local shadowing, authenticated remote transport, ordinary verify findings, reads during seals, concurrent Verify writes and duplicate fallback.
- Go vet and standalone Go build passed. No full suite / actual cloud endpoint, no new data format. Scoped performance apparatus retains default full semantic verification plus independent whole-object and physical pack checks.
