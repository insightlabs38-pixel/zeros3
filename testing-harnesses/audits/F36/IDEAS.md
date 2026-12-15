# F36 ideas beyond scope (not built)

1. **Prices in the remote config.** Put storage, transfer (egress plus
   retrieval), request prices and the minimum duration and size in
   `REMOTE.json` and derive K, R0 and MinDur from them. The `cb` rule then
   replaces `MaxLivePercent` for remote stubs. In F36 it was within 1.10x of
   the cheapest arm in 29 of 30 held-out cells. It needs a product decision
   on who maintains the prices, and a safe default when they are missing:
   never-clean is the cheap default on any tier with retrieval or egress fees.
2. **Verify by checksum, not read-back.** Send `x-amz-checksum-sha256` (or
   CRC64NVME FULL_OBJECT, which real S3 returned on HEAD for a 255-part
   object) with each PUT, and check the HEAD answer instead of reading the
   object back. That halves transfer on every offload (H5: read-back is
   1.01x to 1.07x of the bytes written). It trusts the provider's checksum,
   so it is weaker than a read-back against a lying endpoint. Keep the
   read-back as the sampled audit.
3. **Server-side copy cleaning (UploadPartCopy) for live ranges.** The
   F36 bound saves 9 to 19 % against the best arm only where egress is
   charged, and nothing in-region. On Glacier IR, copies probably still pay
   retrieval (not measured). Worth it only for stores served over the
   internet.
4. **Cumulus-style write-path expiry.** When ingest would deduplicate
   against a chunk that lives in an expensive, mostly dead remote object,
   store the chunk again locally. That carries live data out of the object
   without reading it back, which is how Cumulus cleans for free. The object
   is then collected once its last referenced chunk is gone. This needs a
   per-object "expiring" mark and a dedup bypass.
5. **ETag-based proof contract.** Replace F33's LastModified rule with
   "same size and same ETag as when proved". This removes the clock-skew
   assumption and the multipart-initiation hole that F36 demonstrated. It
   needs the ETag stored in PROOF.json and in the sidecar at offload.
6. **Rotating proof refresh plus a Pastiche alarm.** Use oldest-proof-first
   rotation with a byte budget of live/A per week (bounds proof age at A),
   and add a weekly random spot check of a few hundred records to detect mass
   loss early. Count offload read-backs and cleaning rewrites as proofs. On
   egress or retrieval tiers, use record-range proofs (12x cheaper with
   internet egress) and full GETs only on a longer cycle.
7. **Bundle under online placement.** Online placement offloads one cold
   pack per pass, so bundles never form (H6: 0 %). Delaying offload of packs
   below 1 MiB until enough accumulate, or bundling across passes, would cut
   per-object request and minimum-size charges for small stores.
8. **Grace from retirement, not LastModified, for orphans.** An orphan's
   age is measured from LIST LastModified. On S3 that is the initiation time
   of a multipart upload, so a long upload can look old enough to collect
   while it is still running. Only the DF38 owner lock prevents this today.
   Record the completion time locally, or require a second sighting one grace
   later.
9. **Proofs for F33 managed backups after cleaning.** A rewrite produces a
   new object whose offload read-back is a fresh full proof. Exporting it to
   F33's PROOF.json would let the next backup inherit the proof instead of
   GETting the object again.
