# MA1498: attribute local reads in the remote index builder

Wrap the native builder's ReaderAt and separate layout verification, the complete pack body hash, dictionary-citation headers, and sidecar emission. The metered SHA-256 of each emitted index matched an independent unmetered build over the same verified file. This is local file-layer bytes, not SSD traffic; the second pass may be page-cache resident.

| Pack | Full body hash | Emission | Citation headers | File size |
|---|---:|---:|---:|---:|
| Raw | 5.742 MB | 5.715 MB | 0 | 5.743 MB |
| Blocked DEFLATE | 3.075 MB | 0.885 MB | 2.84 kB | 3.075 MB |
| Native LZRC | 2.654 MB | 0.905 MB | 2.88 kB | 2.654 MB |

The layout proof itself was 5–6 kB in all three cases. The raw fixture rereads nearly its whole payload after the full-pack hash, to verify file records and emit block digests. A bounded forward read that feeds the existing full body and record/block hashes could cut bytes for all-raw packs; preserve every proof and keep compressed/unindexed controls. The exact ReaderAt-derived counters identify the candidate, not a guaranteed latency win. Sidecar byte layout did not change.

Reproduce with the test-only instrumentation diff and the supplied Go test at DF71/72.
