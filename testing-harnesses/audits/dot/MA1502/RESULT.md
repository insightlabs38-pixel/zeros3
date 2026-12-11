# MA1502: co-read the full raw-pack proof and the sidecar record hashes

Test only: walk all-raw pack bytes in offset order, feed each consumed span to the same full-pack SHA-256, and keep the separate record and per-block digests. Compare the complete emitted sidecar against stock for three object alignments on each of three physical pack fixtures. All nine outputs were byte-identical. Publication policy and file format are untouched.

| Pack | Stock → co-read file bytes | Stock → co-read calls | Outcome |
|---|---:|---:|---|
| 19.03 MB large raw records | 38.05 → 19.04 MB | 744 → 164 | All checks identical |
| 4.49 MB mixed raw sizes | 8.48 → 4.50 MB | 195 → 164 | All checks identical |
| 4.10 MB tiny records | 4.14 → 4.14 MB | 129 → 645 | Same nil index; reject this path |

These are ReaderAt bytes/calls, not on-device traffic. Cached mixed-record timing improved in the grouped benchmark (~9.82→7.99 ms median), but large-record trials had major slow outliers (~37/136/274 ms versus ~40–44 ms stock). Timing and slightly higher scratch bytes rule out a default claim. Retest with interleaved elapsed and process CPU receipts and a cheap no-benefit guard. Do not infer speed from byte savings alone.

Copy the supplied Go test into pinned DF71/72. The benchmark creates native raw pack fixtures, no network dependency.
