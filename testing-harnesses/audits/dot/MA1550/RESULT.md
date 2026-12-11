# MA1550: use stack scratch for small remote page acquisitions

**Qualified standalone** on DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`
(engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`). Apply
`remote-page-acquire-scratch-df7172.patch` with zero fuzz.

Up to four page pointers and pending indexes use caller stack
scratch. The same acquisition loop, one lock, ownership, hit
promotion and validation still run. Bigger vectors and non-demand
callers keep existing storage behavior. No page size, cache
admission, accounting, prefetch or network behavior change.

[MA1549](../MA1549/RESULT.md) measured 1→0 warm vector allocations
for 4 KiB and 48 KiB, same allocation on 128 KiB. Timings at wider
sizes varied. This is a per-read allocation improvement, not a
remote throughput claim.

The clean patch served the controlled eight-reader single-page
test with exactly one miss, seven waiters and one GET. Normal and
race passed 60 exact signed ranges each across real offload modes,
reopen, raw span, disk-cache restart, and recall/collect controls.
Normal producer identity and Linux amd64/arm64 builds passed.
