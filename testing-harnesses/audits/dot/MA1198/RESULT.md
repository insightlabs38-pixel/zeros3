# MA1198: a charged-space snapshot is not a concurrent admission bound

**Reject snapshot-only as a protection contract.** Overlapped exact
whole reads of Pingora and curl after warming zlib. Across the six
2/3 MiB active-scan lanes, stock removed 4–8 files per lane and the
one-slot headroom estimate still removed 1–4. The alternate locked
no-eviction put removed none, skipping 90 or 154 offered slots at full
charge. This does not forbid ordinary demand eviction and says nothing
about a physical filesystem hard limit.

The locked arm kept the warm peer at both caps (no return requests,
compared with 22 GETs/557,056 bytes stock). At 2 MiB both later Pingora
prefix and tail got all bytes from cache. At 3 MiB the prefix still
fetched 393,216 of the stock 442,368 bytes and the tail fetched
400,046 bytes across two passes, versus zero for snapshot-only and
486,743 for stock. At this cap either scan can consume the first batch
of slots; zero active-scan evictions is not a fairness guarantee.

1,332 signed comparisons across 18 independent stores and all deep
checks passed. No concurrent lane had a demand or seed write in the
active scan. We have not qualified mutex hold time, alternate return
order, demand path under mixed load, or repeat stability. Keep the
write guard experimental; next compare bounded allocation between
competing scans and an unseen interior-revisit lane.
