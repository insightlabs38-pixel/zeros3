# MA117 first active checkpoint

MA116 selected encoder retains aliases after its intended candidate eviction. Instrumentation measured pre/post-reset object identity (same pointer counted once) and logical sizes of retained index arrays, not RSS. All measured stock assets restored exact original bytes.

| Input | Group reset events | Row indexes still held immediately after a reset | Retained index arrays |
|---|---:|---:|---:|
| Roslyn 4.14.0 | 33 | 21 | 16,024,929 B |
| Reflection.Metadata 10.0.4 | 32 | 20 | 2,816,970 B |
| Json.NET 13.0.4 | 28 | 16 | 2,625,632 B |
| System.Text.Json 10.0.4 | 30 | 18 | 2,890,261 B |

Preserve decoder alias acceleration while repairing encoder lifetime. Independent resets / local no-alias, dispatch sort variants, per-group binding, and narrower decoder table walks are all pending controls. The previous allocation measurements remain valid as allocations, not peak live memory. All source changes are experimental patches on audit/dot.
