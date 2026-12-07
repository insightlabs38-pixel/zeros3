# MA447: decoder table reuse reduces allocation count more than bytes

The native translator builds source Huffman decoders per frame. Cache at most 16 immutable decoder pairs across frames within one read, preserving the existing frame-local cache for every table and keeping one-frame reads separate. No cache is shared across reads; same source table validation and frame hashes. The native replay uses a verified in-memory callback to isolate computation rather than timing a signed or physical I/O path.

Use two reversed process orders and five samples per process, with 4 KiB, 64 KiB and whole-archive reads compiled on authentic release archives against a 32 KiB basis. Check every output and the semantic source work. All four binary runs passed, with 3,520 exact queries.

| Case | Stock → candidate B/op | Stock → candidate allocations/op |
|---|---:|---:|
| Lua 4 KiB | 282,358 → 281,882 | 56.4 → 55.8 |
| Lua whole | 2,246,936 → 2,198,278 | 453 → 384 |
| nginx 4 KiB | 238,753 → 238,000 | 63.45 → 62.65 |
| nginx whole | 9,965,126 → 9,770,896 | 2,329 → 2,038 |

The hot 4 KiB case gets almost nothing; whole replays reduce allocation count roughly 12–15% but bytes only 2%, and elapsed whole performance is mixed. More state and code are not justified by this result. Do not select; reuse only if future profiles show a larger frame overlap cost. No physical media claim.

Reproduce on exact MA443 with LR222 inputs, LR232 compiler helper and the included test. Compare unmodified and patched builds: `LR222_INPUT=… go test -count=1 -run '^TestMA447NativeReplayTableCosts$' -v`.
