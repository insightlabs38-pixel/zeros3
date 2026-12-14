# MA3090 · Qualified smaller queued root records

Stand-alone `sealed-df94-lean-root-commit-metadata.patch` targets
DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Candidate
Git blob `a688e048a16d73886324e22795eb6d2b72746144`.
Do not stack it with other stamped patches.

Both construction paths now carry only the four manifest scalars
read by the commit and namespace row; already-staged manifests,
journal bytes, digests, ownership and callback ordering are unchanged.
The actual native request type shrank 368→224 bytes (39.1%).
Matched stock/candidate binary runs had one identical signed wire
digest and exact reopened archived bytes. Allocation medians were
1.755→1.593 MB for 1,000 missing keys, and 488.2→468.0 KB for batches
with 128 real deletes. Wall time was mixed; no speedup claim.

All 12 focused and 12 race groups passed including grouped publication,
write-failure and panic controls, alongside exact patch reapply and
both Linux builds. This patch is not in MA3087.
