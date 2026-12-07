# MA343: Stream retained history into the existing mark steps

**Selected for lower transient allocation.** Reachability without a root observer no longer builds an intermediate flat history slice. It appends final steps as each namespace history row is decoded, preserving namespace order, stored-history order within a key, the same epoch/current-view lease, and identical error propagation. Observer-backed scans retain the original newest-first sort.

Generated signed store: 8,192 PUTs across 1,024 keys, producing 7,168 retained roots. Measure identical closed-store copies with replay-only namespace, then copy it once, publish the real V4 namespace checkpoint, close, and require the history pages to be adopted on reopen. Every one of 24 runs matches exact UUID/digest and chunk/length sets and the same eight-epoch revalidation vector.

| Physical namespace source | Stock / candidate / stock-repeat allocation | Stock / candidate / stock-repeat CPU time |
|---|---:|---:|
| Journal replay overlay | 10.724 / 9.337 / 10.722 MB | 17.19 / 17.41 / 19.69 ms |
| Published V4 history pages | 13.375 / 11.991 / 13.376 MB | 17.89 / 19.05 / 22.12 ms |

No CPU speed or RSS claim. Existing version, snapshot, reachability, placement and DF48 gates, focused race, and standalone vet/build passed. No format or policy change; only an audit overlay.

Reproduce from MA342 raw SHA-256 90bc53918320c770ae26aba128cd3d2ec5b0de2b6924cae837122e3ee212c75d; apply selected.patch for 5cbf0d9792abcea7b37ac9f0982f2f48b6abf8fb9c62eece3302ee50ba8eacb3. Compile each arm with the Go tests in code/. Set MA343_STORED_FIXTURE and MA343_PREPARE_ONLY=1 to seed on stock; copy the closed fixture before each launch. On a separate copy, instead set MA343_CHECKPOINT_ONLY=1 to publish V4; require it via MA343_CHECKPOINT_REQUIRED=1 in each copy tested. Match stock/candidate/stock-repeat using the rotated order of the raw files. Run code/aggregate.py against the raw logs to validate vectors and compute medians.
