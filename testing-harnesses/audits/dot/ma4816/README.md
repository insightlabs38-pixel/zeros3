# MA4816: compact buffered inventory in real signed requests

Real loopback source servers and validated legacy/paged
snapshots over a stored manifest. All 36 signed samples per
lane matched summary and ordered-key identity; 64 and 24,000
entries in fresh rotated comparisons. Existing real signed
restore, same-store batches, snapshot witness/deletion and
conflict checks passed normal and race. Short-body retry and
late typed failure kept exact outcomes, including no calls
to the destination on invalid inventory.

At 24,000 entries, ordinary retained inventory fell from
2.71 MB to 1.33 MB in both formats. Combined source/client
process allocations fell about 6.09 MB: legacy 87.27→81.19 MB
and paged 96.51→90.42 MB. The candidate won both timing
controls in 2/3 legacy and 0/3 paged ordinary rounds; race
1/3 and 0/3. **No reliable signed elapsed win.** This is
not server-only heap, process RSS or end-to-end wide restore.
The separate outcome controls restore smaller real namespaces.

Same bounded response buffering, body bytes, transport
retry logic and exact stock error fallback. First fixture
compile failed on a stale variable reference; corrected it
before collecting any measurements. MA4822 will qualify
a clean wide-only guard rather than changing all restores.
