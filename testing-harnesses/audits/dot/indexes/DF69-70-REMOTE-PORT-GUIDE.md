# DF69/70 remote I/O: port guide

Read-only source `08fcb4bc81baa544ca6de6cd497847a66afe47a3`.
This is an index of independently tested artifacts, not a merge
recommendation. On a newer base, replay selected changes, regenerate
producer/source identity and rerun the affected signed/normal/race
checks. No tested patch changes the storage format or cache policy.

| Port | Where it pays | Qualification |
|---|---|---|
| [MA1191 binary offload observer](../MA1191/RESULT.md) | Planning allocations | Independent or MA1184 add-on |
| [MA1248 sparse offload metadata lookup](../MA1248/RESULT.md) | Cold sparse plans on persisted locators | Dense fallback; standalone includes MA1191 or use MA1191 add-on |
| [MA1200 tier maintenance](../MA1200/RESULT.md) | Dry plan/status and repeated move allocation | Combined patch plus verifier add-on |
| [MA1213 whole-object bundle union](../MA1213/RESULT.md) | Fewer GETs at same bytes on eligible bundled reads | Separate [overlap/fallback gate](../MA1219/RESULT.md) |
| [MA1208 cache write frame](../MA1208/RESULT.md) | Heap traffic when disk pages are populated | Same slot bytes and origin traffic |
| [MA1216 failed cache probe frame](../MA1216/RESULT.md) | Existing sparse-file holes | Separate from write-side change |
| [MA1230 combined disk frames](../MA1230/RESULT.md) | Write and failed-probe allocations together | Standalone or MA1208 add-on; no additive speed claim |
| [MA1215 direct stub-index output](../MA1215/RESULT.md) | Blocked table and cited dictionary build allocation | Not a decoder change |
| [MA1222 raw-index scratch](../MA1222/RESULT.md) | Raw native index build allocations | No output pre-layout |
| [MA1226 combined index build](../MA1226/RESULT.md) | Raw and compressed construction allocation | Independent or MA1215 add-on |
| [MA1224 compact read-index rows](../MA1224/RESULT.md) | Cold parser allocation and row lookup | Same wire format, charge, cap and LRU |
| [MA1227 serial recall proof](../MA1227/RESULT.md) | 24-pack recall allocation | Standalone, no altered scan, SHA or tier copy |
| [MA1236 clipped scan slabs](../MA1236/RESULT.md) | Short and terminal window payload buffers | Shape-changing idle penalty in MA1266; no default |
| [MA1273 short-only slabs with full reuse](../MA1273/RESULT.md) | Narrower active/idle memory savings on small packs | Alternative to MA1236; preserves charge and full readback |
| [MA1257 one-pass single-pack PUT](../MA1257/RESULT.md) | Reuse one owned buffer for source proof and signed upload | Bundle and multipart paths unchanged |
| [MA1258 inline first cohort owner](../MA1258/RESULT.md) | Less nested-map work for singleton owners | Standalone includes MA1248; separate incremental form |
| [MA1265 composed offload and single PUT](../MA1265/RESULT.md) | Qualified planner plus independent single-pack source proof reuse | Standalone or MA1258 add-on; no additive performance claim |
| [MA1270 read-index build + decode portfolio](../MA1270/RESULT.md) | Smaller construction scratch and immutable parsed rows | Same sidecar wire and charge; standalone or MA1226 add-on |

Do not import the oversize-disk admission experiments by default:
[MA1201](../MA1201/RESULT.md) and [MA1207](../MA1207/RESULT.md) show
interior/edge tradeoffs. [MA1218](../MA1218/RESULT.md) separates
compaction from fuller charging; [MA1221](../MA1221/RESULT.md)
rejects the projected blocked-span planner on signed path value.
[MA1233](../MA1233/RESULT.md) holds descriptor borrowing after warm signed A/A.
[MA1225](../MA1225/RESULT.md) holds LRU shortcuts; [MA1235](../MA1235/RESULT.md)
holds duplicate index load coalescing. [MA1234](../MA1234/RESULT.md) verified
signed four-slot multipart bytes and lower process allocations, but not a
reliable speed improvement or engine patch. [MA1231](../MA1231/RESULT.md)
separates slab sizing from admission. [MA1241](../MA1241/RESULT.md) did not reproduce the sized-only peer tail signal under A/A; [MA1244](../MA1244/RESULT.md) and [MA1247](../MA1247/RESULT.md) keep actual charging and foreground reservation separate, not selected defaults. [MA1256](../MA1256/RESULT.md) holds request reservation after a real deep-Verify run. [MA1254](../MA1254/RESULT.md) exposes idle class-pool retention in phased bursts; active slab savings do not bound idle heap. See the [full index](DF69-70-REMOTE-IO.md) for experiments.

[Upload study index](DF69-70-REMOTE-UPLOADS.md) separates the one-pass port from bounded ReaderAt and multipart experiments.

[Replay instructions](DF69-70-REMOTE-REPRO.md) and [selection caveats](DF69-70-REMOTE-DECISIONS.md) describe the tested scope.
