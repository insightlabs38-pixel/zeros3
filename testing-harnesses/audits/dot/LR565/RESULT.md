# LR565 | Count the pages the signed path actually touches

Follow [LR564](../LR564/) with a test-only trace at the local pack-file interface. Count file+page pairs distinctly per request at 4 KiB and 128 KiB alignments; add across the same 24 requests per cell. No wall-time or SSD claim. All 576 signed range responses still match the source bytes and no paths are emitted in the trace.

| Default reader | Blocked locality: 4 KiB pages / 128 KiB regions | Blocked recon |
|---|---:|---:|
| B5, 4 KiB range | 238 / 58 | 246 / 62 |
| B5, 64 KiB range | 382 / 64 | 390 / 66 |
| Release, 4 KiB range | 209 / 65 | 203 / 65 |
| Release, 64 KiB range | 420 / 91 | 415 / 91 |

The planner predicted a 25–26% reduction in its whole-record window proxy. The selected native region counts increased for B5 and were unchanged for the release fixture. This does not support a default reconstruction layout, even accounting for placement rather than returned bytes alone. The [MA1716](../MA1716/) pack framing correction fixes controlled boundary accounting, but does not by itself validate the proxy for signed sparse reads.

Apply the test-only instrumentation patch to the pinned DF77/78 engine; use lr565_test.go with the B5/authority and signing fixtures used by LR562 and the same verified release inputs. Do not ship the instrumentation.
