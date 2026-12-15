# MA3320: Per-ingest-buffer padded-run gate, exact but not default

48 ordinary plus 16 race signed PUT/GET pairs: all selected
the actual ingest pipeline. Every body, ETag and SHA of every
chunk matched stock. Inputs are the full publisher-checked
OpenBSD disk images and the same curl tar control as MA3314.
Ordinary median signed transfer times after signing (ms):

| Input | Stock | 2/8 | 4/8 | Stock repeat | Gated buffers 2/8, 4/8 |
|---|---:|---:|---:|---:|---|
| amd64 | 12.97 | 12.88 | 12.35 | 12.31 | 1, 0 |
| i386 | 9.31 | 9.47 | 8.73 | 9.16 | 0, 0 |
| padded arm64 image | 78.78 | 75.49 | 73.84 | 81.01 | 33, 27 |
| curl | 7.84 | 8.50 | 8.26 | 7.93 | 1, 0 |

Selectors only choose the algorithm; actual equality proves
every skipped byte. No persistent or boundary change. Do not
enable the 2/8 selector on this evidence; curl was slower.
Even the 4/8 policy is held for an independent publisher,
raw-vs-delivery controls, and variation across more inputs.
[LR904](../lr904/PLAN.md) defines those checks.

[Normal](raw/focus.log) · [Race](raw/race.log) · [Input hashes](raw/image-inputs.jsonl)
