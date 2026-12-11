# MA1402: reuse verified context-training inputs in later staging

Test-only bounded memo of already-read small-record context samples in ordinary offline staging, after MA1396. At most 256 KiB retained capacity in each active batch; staging reads an immutable memo or the same ordinary verified source. No context scoring, payload encoding or fallback changes. All 24 reopens verified, with matching pack IDs and sampled bodies.

| Shape | Sample input hits per repack | Whole-repack allocation | Memo faster |
|---|---:|---:|---:|
| Few source packs | 1,034 | 81.06→79.14 MB | 3/6 |
| Many source packs | 983 | 83.85→82.90 MB | 2/6 |

The observed ~1.05 MB cumulative retained input capacity is summed over four batches, not one simultaneous memo. Lower allocation did not establish a runtime win across source shapes, and this introduces deliberately retained input while staging ownership work is reducing it. Keep as a reproducible experiment, not part of the qualification bundle.
