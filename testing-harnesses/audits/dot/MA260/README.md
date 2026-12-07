# MA260: preserve the native SHA proof for immediate owned manifest reads

Base: selected MA252 on closed DF46. Inspected manifest publication and both reader entry points, packed and loose CAS decode returns, handle-backed scratch and the MA252 diagnostic projection memo. A successful CAS read actually checks the returned payload against the requested digest. An error fallback to a UUID-path file does not. A non-nil handle can own reused buffers: that return never carries proof.

The patch reuses only the first completed SHA proof in the owned path. It does not reuse validation across files, reads, or generations. UUID fallback keeps its native error order and full hash. Serving-cache, GC, repack, defaults, hashing algorithms and wire format are unchanged.

| 512 rows | SHA-reuse lab / stock | Exact read / stock | Exact A/A |
|---|---:|---:|---:|
| Packed JSON | .871× | .905× | 1.057× |
| Packed binary | .855× | .841× | 1.083× |

224 timed observations in each of the isolated and native panels: 8 shapes × 7 paired rounds × 4 arms. Heap essentially unchanged; not a claim about small JSON or UUID fallback timings. The first native panel included typed-output comparisons in the timed loops; an independent confirmation omits these comparisons. Exact controls verify packed bytes, ineligible handle returns, corrupt-pack → good UUID fallback, corrupt-pack → mismatched UUID rejection, and original malformed-file errors. 18 focused normal, four race, standalone build and vet passed before any selection.

See the raw receipts and reproduction commands. Do not extend the proof to reused scratch buffers or cache hits without a separate contract.

Confirmation (11 rotating rounds, no timed equality comparison): at 512 packed rows, JSON .867× and binary .924× versus A/A 1.049× and 1.047×. At 16,384 direct-file rows, both families were 1.067× versus A/A 1.019× and 1.026×. The test compares native old behavior in the same candidate executable; it does not explain the direct-file cost. **PROMISING, no ordinary overlay change.** Preserve exact qualified code; isolate the loose-path difference in a clean follow-up before considering selection.
