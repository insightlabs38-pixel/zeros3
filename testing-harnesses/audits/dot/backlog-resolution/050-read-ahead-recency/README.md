# Recency-aware remote stream detection (DF80 baseline failure)

**Accepted narrow age guard.** Exact owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e`. This corrects an existing deterministic false read-ahead case, not a changed assertion. Unit049 independently reproduced `TestDF80Readahead/random` in ten pristine owner and twenty rolling28 runs: one window instead of zero.

A native trace on rolling29 reproduced the same window in three runs. At the first trigger, the prior stream end was 1,479,991, the new read began exactly one page later (16,384-byte gap), the tracked stream had not been touched for **22 other reads**, and it had only three misses over a 34,215-byte span. This is a stale, unconfirmed stream crossing the existing 16-entry tracking capacity, not a continuous read. Three sequential controls triggered after age one with zero gap, and continued normal read-ahead windows.

The narrow change requires an unconfirmed stream to have been active within the existing number of tracked streams (`remoteStreams`, 16). Confirmed windows retain existing policy, gap tolerance, normal demand handling, fetch bounds, cache admission and validation. New local native tests prove that a short streak interrupted by more than one table turn does not trigger and that four recently active interleaved streams still trigger. The original deterministic random test is unchanged.

Independent pristine DF135 patch replay engine `121e88497c196b4946c80b7a8048e83b643b16b3`, patch SHA256 `06d5133722476e3a8cff535f0383b935b068fe902dbf9fe59143ff5528a77d95`. Six selected ordinary and six outer-retire cases passed on the independent candidate; the same six/six pass on rolling29 plus this change. These include the original full DF80 readahead test, deep verification, disk seeding, hedge and the two new exact read controls. No full gate claimed.

## Beyond the original failing seed

A simple independent model of first-window decisions with all fetched pages kept reproduces the actual 2,502,324-byte random fixture's first false trigger (request128, age22, three misses, 12,288 actually requested forward bytes). A 1,000-seed model panel found 531/1,000 traces with at least one false window for 200 random 4KiB requests, versus 287 with recency. Adding a forward-progress predicate plus 32KiB actual observed-demand requirement gave zero in this model. The model intentionally omits eviction and network scheduling; it is a mechanism screen, not an engine measurement.

A rotated three-mode native panel (stock, age-only, age+forward+32KiB coverage) tested 12 deterministic random seeds, each fresh owned loopback fixture, all exact.

| Metric across 12 traces | Stock | Age-only | Coverage variant |
|---|---:|---:|---:|
| Windows | 7 | 1 | 0 |
| Prefetched pages | 13 | 5 | 0 |
| GETs | 1,304 | 1,303 | 1,306 |
| GET bytes | 24,430,316 | 24,397,548 | 24,381,164 |

A mixed native trace interleaves four sequential readers with eight random 4KiB reads per iteration. Three additional repetitions per mode (after one initial characterization), median stock/age/coverage: windows 12/11/10, GETs 126/128/126, bytes 2,502,324/2,502,324/2,485,940. Every response matches exact expected bytes. There is no broad throughput claim from these local traces.

The wider coverage variant passes identical focused cases in both modes, with stronger idealized-model selectivity, but the extra native saving over age-only is just one window and 16KB over the twelve random traces; mixed behavior changes. Hold that policy and its additional state until representative fragmented scans and WAN latency controls justify it. The narrow age guard fixes the known baseline without a new byte threshold. The original trace, model and wider experiment are retained separately, not part of native accepted patch.

Reproduction: apply changes.patch at owner pin and compile native root tests; select TestBacklogRemoteStaleReadAheadStreak, TestBacklogRemoteRecentInterleavedStreams and existing TestDF80Readahead. Lab trace and panel patches target exact rolling29 engine `ad4125f4c99be8af688bdf913443c32bf94ef029`, not pristine owner. Apply each separately, compile the root tests; panel modes are test-only. No user data or external provider used.
