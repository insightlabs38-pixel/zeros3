# MA768: Compact journal identity allocation screen

Closed DF63, Go 1.27.0, actual sync-written native stores. Warm cache, no namespace checkpoint, nine interleaved trials of three reopens each; automatic GC disabled only during timing. Every mode compared all visible roots and complete ordered histories, and every compact PUT payload matched incumbent decode parity. Initial fixture errors (flat vs grouped reader selection, binary-group opt-in) were fixed before taking measurements.

| Native journal shape | UUID scratch CPU | Allocated bytes | Allocation count |
|---|---:|---:|---:|
| Flat compact inserts | 0.9311 | 0.9753 | 0.8765 |
| Flat compact overwrites | 0.9505 | 0.9493 | 0.8557 |
| Grouped compact overwrites | 1.0188 | 0.9493 | 0.8556 |
| Flat JSON control | 0.9959 | 1.0000 | 1.0000 |

The two overwrite lanes narrowly meet the predeclared 5% allocation gate, in all nine rounds; JSON is neutral. CPU was noisy, and the grouped control gives no speedup. ETag-only scratch is neutral for allocation; drop it. UUID-only clean patch is queued for grouped/flat replay and producer-identity qualification. The measured streams had same-ID versions; qualification separately covers distinct current/version UUIDs and their previous-version fields.

Lower-bound design accounting (not proposed removal): compact overwrite payloads carry around 482 KB of archived projection out of 1.073 MB payload; it includes the journal's only complete consume-on-replay description of that history change. Content-type framing accounts for 173 KB (includes both current and archive type). Here all content types were identical, deliberately an upper-redundancy fixture. Flat file 1.188 MB vs grouped file 1.803 MB is separated from payload bytes; the difference includes group framing and cannot be interpreted as media write amplification.
