# MA415: refresh only the unread authority-group tail

**Native qualification complete; not yet composed.** On a growing open group, the current reader rereads the entire group but parses only bytes from the last complete frame onward. Start the read there. Keep absolute frame offsets, damage spans and seal positions; retain the original full-read path if the file shrinks or the watermark is inconsistent. Initial open, explicit verification, compaction scans, CRC checks, generation ordering and sync behavior stay unchanged. An observed torn suffix is still reread when growth makes it complete. No new format.

| Existing frames | 64 native refreshes, old → new | Aggregate allocations |
|---:|---:|---:|
| 500 | 2.25 → 0.31 ms | 3.81 → 0.14 MB |
| 15,000 | 24.37 → 0.37 ms | 96.51 → 0.084 MB |

Both variants produced the same winner map, file offsets, layout and entries. Byte-cut comparator agrees with the original absolute scanner at every suffix boundary; B9 cross-process/grouped lifecycle/frame scan, B10 stale views and DF45 identity passed. Timings exclude writer/fsync cost and use one underlying cloud filesystem. This is not an end-to-end PUT speedup. No extrapolation to full group recovery or a marked sealed file. Run race/static and reconstruct after final composition before selecting.

Reproduce on the closed-DF48 MA411 overlay, apply native-candidate.patch and copy both Go tests. Run go test -run '^(TestMA415.*|TestB9(FrameScan|CrossProcess|GroupedLifecycle)|TestB10GroupStaleViews|TestDF45ProducerIdentity)$' -count=1 -v.
