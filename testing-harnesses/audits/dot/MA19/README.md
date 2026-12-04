# MA19: tier resolution, exact classification and remote cache paths

DF32 lines 36143–38100. Seven independently tested changes selected. One exact fill experiment was measured and retained but not selected. No published engine/default/format change and no external endpoint used.

| Path | Local result |
| --- | --- |
| Scope and bucket policy index | 4,096 rules per scope: 17.21 µs to 0.213 µs per resolution; compiled policy 1.47 to 1.62 ms. Final immutable slices avoid the first candidate's repeated per-bucket allocations. At the 8-prefix-plus-overrides lane, compilation still costs ~2.7 µs more and lookups save ~40 ns each. Truly small scopes keep their linear scan. |
| Single locator classification walk | On a native 4,096-record pack with duplicate modeled copies, 2.63 to 2.05 ms, paired −22.2% (4/5 faster). The designated first copy and every keep/redundant/moved/dead count match. |
| Tier accounting | With 32,768 targets: 10.15 to 1.76 ms in the controlled fixture, no counter or map difference. Preserves shared-hottest promotion and all requested tiers. |
| Canonical successful Content-Range | 1.40 µs to 44 ns; 11 to zero allocations. Exact expected bytes shortcut only; original diagnostics and all body checks remain. |
| Retry prefix scratch | 24 pages, normal short transport then identical immutable bytes: 761 to 429 KB/op, 267 to 241 allocations. Wall varies with the unchanged randomized backoff. |
| Cache acquisition atomics | 128 ready pages: paired −7.9% in 4/5 runs; four-page lane inconclusive with unchanged allocations. Same LRU order and finalized counters. |
| Signed URL preparation | 216 to 131 ns and 336 to 144 B/op in the helper. Concatenation only, no destination, signing or escaping semantics changed. |

The fill variant borrows contiguous page vectors and uses short stack scratch. At four pages it saves two allocations, but in the 128-page lane the paired wall estimate regressed 12.1% with mixed results. Keep it as attribution, not in the selected stack. Native pack alignment and cache-fill ranges were checked with expected bytes and run identities, including ready holes and a final partial page.

Qualification: 28 affected tests on base and selected stack, 16 race-enabled runs, and six focused checks with MA17, MA18 and MA19 composed.

These timings isolate native components. No WAN p95, production throughput or end-to-end S3 speedup is claimed. See [method](METHOD.md), [reproduction](REPRODUCE.md), and [raw receipts](raw/).
