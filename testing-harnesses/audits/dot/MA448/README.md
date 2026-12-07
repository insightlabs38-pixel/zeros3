# MA448: transfer the bitwriter's final buffer only when it never flushed

MA446 pre-grew an outer buffer without avoiding the copy. Here a non-raw frame whose inner bitwriter has not streamed any bytes takes its sole final flush instead. A frame that already flushed uses the stock outer buffer. Finish padding, bit bounds and frame/whole digests are unchanged; the writer is no longer used when the last slice is taken. Existing raw frames bypass the entire path.

The verified in-memory replay test saw nginx allocation per 4 KiB request ~239→202 KB and whole replay ~9.97→8.59 MB, both around 15% less. Lua was 2–4% less. Run the actual native served reader in two reversed process orders as a separate gate (four binary runs, 18,432 byte-checked range requests, no fallback). Across all three basis layouts:

| Family | Warm B/read change | Process-cache-cold B/read change | Elapsed result |
|---|---:|---:|---|
| Lua | −0.5% to −0.9% | −1.1% to −1.3% | Warm p50 +2.0% to +4.9% |
| nginx | −3.7% to −4.6% | −1.9% to −2.7% | Small, mixed median changes |

**Do not select alone.** Savings in replay itself are real, but the served path erases most of them; the capturing callback adds a small extra allocation per coded frame. Retain the exact mechanism for an ablation with the bitwriter's *inner* staging allocation, rather than assuming either earlier outer pre-growth or this copy elimination dominates end-to-end. No signed HTTP, media-I/O or whole-engine speed claim.

Reproduce from exact MA443 with the included patch, LR234 native served and MA447 diagnostic sources, and original LR222 inputs. Apply only this patch to the common base to compare; the raw log's MA447 label is the reused diagnostic, not the previous table-cache patch.
