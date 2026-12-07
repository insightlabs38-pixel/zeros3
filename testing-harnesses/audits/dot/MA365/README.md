# MA365: One verified cache lookup for a warmed partial span

When a restartable chunk is already verified and resident, the span probe detects the hit, discards its bytes, and asks the whole-chunk path for the same cached chunk. The candidate returns the requested slice from the first verified hit if its length matches and the retirement fence permits it. A queue, cache miss, expiry, or ineligible entry retains the existing path.

The real store fixture produced identical bytes on 72,000 warmed 2 KiB partial reads across six matched launches. Each 12,000-read arm counted 24,000 stock lookup hits versus 12,000 direct lookup hits. The direct variant preserved revalidation of an expired entry and refusal of a retired chunk. Elapsed ranges overlapped (stock 4.73–6.57 ms, direct 4.21–6.32 ms per batch). This is one warmed fixture inside the native reader, not service or cloud throughput.

**No default.** A second lookup currently also increments feedback counters and refreshes the entry's recency. Removing it changes adaptive admission inputs, so a held-out workload should compare single-hit accounting against preserving the old effective weight. The small, noisy timing differences do not justify choosing a policy yet. This candidate makes no format, durability or payload-verification change.

Both patches start on MA360 raw 57d784bb867824a77ba11dcc0eb0e520acb0e56f0d4b5cfd10fae4094dd9e004. The tested ablation.patch switches the two routes in the same binary; direct.patch is the corresponding version without the experiment switch. Run TestMA365NativeCachedSpan using the ablation and the MA355 repository test migration.
