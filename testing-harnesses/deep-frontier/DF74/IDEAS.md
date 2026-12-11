# DF74 ideas

| id | idea | rationale / evidence | cost / risk |
|---|---|---|---|
| D74-E | A native record encoder with a bucketed double-hash matcher (go1.27 L6 style) plus lazy evaluation, to reach pdEncoder's ratio at flate-6 CPU | pdEncoder (chain 16, lazy 32) stores 1.6–3.0% fewer bytes than flate-6 on records > 4 KiB (src, big, json) but costs +40–72% CPU; its time is chain-walk latency (raw/encoder-sweep.txt). Maintenance encoding is ~60% of DF72's pass CPU, so the same bytes at flate-6 CPU, or flate-6 bytes at lower CPU, is a default-path gain. | No format change (any valid DEFLATE decodes); needs a pinned-output-free encoder, admission at exact size, and a fuzzed round trip. Keep only if it dominates flate-6 on held-out data. |
| D74-F | Read-cost-aware block choice for tiny records: prefer the fixed code when a dynamic block saves fewer than N bytes | After DF74 a dynamic header plus table build still costs ~2.5 µs, about a quarter of decoding a ~600 B preset record (codec 4, the default small-object path), while fixed blocks reuse prebuilt tables. | Trades stored bytes for small-GET CPU; needs the per-record byte delta distribution and read heat to set N. |
