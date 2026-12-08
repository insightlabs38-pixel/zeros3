# LR356: ordered trace rescues grouped lookup only on TypeBox

Four genuine MA696 native optimize traces, 208 measured cells and 41,124 exact read probes. Pre-scope first-touch order supports a group layout whose performance is measured on the later actual post-prune/warm passes; never use the later order to set it. Compare portable Python scratch CPU, not Go engine/runtime. CPU bands below are warm, in-process, with real ext4-file accounting and 256 KiB decoded-cache cap. Native frames are independently decoded; grouped layouts authenticate each reconstructed group.

| Family | Native frame pack | Order-aware pack | Later warm hits | Native CPU µs | Order-aware CPU µs |
|---|---:|---:|---:|---:|---:|
| Babel | 98,304 B | 69,632 B | 11/14 | 47–151 | 175–218 |
| Svelte | 208,896 B | 155,648 B | 77/85 | 211–243 | 667–673 |
| TypeBox | 860,160 B | 593,920 B | 355/375 | 2,348–2,730 | 2,248–2,257 |
| Vue core | 692,224 B | 532,480 B | 2/7 | 75–79 | 416–419 |

LR352 random access was strongly negative. Similarity-only still fails even with 256 KiB; TypeBox order learned from scope is the exception, costing up to 244 KiB retained decoded data for 31% starting packed-file savings. TypeBox post-prune remains distinct from steady warm; this screen uses a single acquisition per family. Do not generalize or replace independent frames. LR358 tries leaving sparse classes independent.
