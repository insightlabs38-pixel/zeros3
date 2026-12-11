# MA1369: short raw manifests can be a useful serial-repack tradeoff

Test-only policy retains verified live manifest records up to
128 bytes while compressing the body records normally. This run
pins one maintenance worker so both arms execute the same known
writer path. All stores passed deep verification and each lane's
signed 1,000-key XML pages were byte-identical.

| Lane | Pack-file bytes before → after policy | Raw roots before → after | Median LIST |
|---|---:|---:|---:|
| Tiny objects | 734,089 → 744,651 | 0 → 1,200 | 2.77 → 1.47 ms |
| 4 KiB objects | 1,997,848 → 1,997,870 | 1,196 → 1,200 | 4.46 → 1.66 ms |
| Rich metadata | 742,281 → 742,281 | 0 → 0 | 3.73 → 3.61 ms |

The tiny lane's ~1.4% space premium and 7/7 lower LIST time
are promising. The 4 KiB timing difference is not plausibly
attributable solely to changing four record codecs and is
not evidence for a speedup. Nearly all its ordinary serial
roots stayed raw, unlike the earlier default-worker fixture.
Investigate worker-path and source-content sensitivity before
considering a codec policy. Do not keep long metadata raw.
