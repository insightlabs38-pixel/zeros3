# Reproduce MA265

Apply `patches/wide-joined-preview.patch` with zero fuzz to the selected MA262 source SHA-256 `109f96379773673517a4d7a452e0d8b57d19fe58f2deb7d31994903214d32612`. Result SHA-256 `4c713a44ab6a65d639ce15f0b0dd887d53f87a0f08ff083beb16951d210b77ab`. Go 1.27, GOMAXPROCS=2, GOGC=73, ext4 TMPDIR, pinned CPU pair.

Run `go test -v -count=1 -run '^TestMA265JoinedPublicationPanel$' zeros3.go ma265_joined_test.go` for old 0, preview 1, old A/A 2. Widths identify raw metadata value size, not native encoded manifest size, because JSON escaping can expand it. Compare medians of paired cumulative allocations and wall. Verify signed readbacks with root tests plus `ma265_signed_test.go`; exact normal and race selections are in raw logs. Do not run both test copies from other patches in one checkout.
