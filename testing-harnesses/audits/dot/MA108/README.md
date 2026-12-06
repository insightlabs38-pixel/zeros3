# MA108: bounded metadata reservation for native DEX encode

**EFFECTIVE for encode allocations.** The encoder's first metadata walk reserves capacity from existing section bounds. For larger hints it waits for 128 structurally checked items. It does not change decode's reservation policy, wire, reader or callback order, or any format.

| Authentic DEX | Walker allocated before→after | Full encode allocated before→after |
|---|---:|---:|
| Loop | 14.59→3.05 MB | 80.24→68.70 MB |
| Calendar 24 | 5.67→1.27 MB | 46.41→42.00 MB |
| AntennaPod 3.13.0 | 9.27→2.19 MB | 73.04→65.96 MB |
| KISS secondary | 0.51→0.20 MB | 3.82→3.52 MB |

On eleven DEXs the accepted item count matched the existing section-table hint exactly (394,247 items). Independent smaller capacity caps, cached count quartets and group cursor changes did not offer the same general allocation gains. More than 99.7% of count quartets fit the cached single-byte shape, yet the isolated speed gain was not dependable.

The broad reserve also improved decode allocation but gave mixed decode timing. Seven paired Loop runs had median 1.11× baseline elapsed; identical-binary A/A varied 0.69–1.65×. A short CPU profile did not isolate a regression. That is not sufficient evidence to broaden the default path. Whole encode timing also varied: Loop 413→384 ms, AntennaPod 424→393, Calendar 240→286, with overlapping ranges. Prefer the deterministic allocation result; don't claim a general throughput win.

The encode-only candidate preserved 96 native wire/output receipts and all 24 native source/sink traces. Seven exploratory configurations matched 99 generic source/error/metadata receipts. The bound/threshold oracle, focused managed tests, fidelity race subset, vet and standalone builds passed. [Method](METHOD.md) · [Reproduce](REPRODUCE.md).
