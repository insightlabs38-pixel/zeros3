# MA271 complete: reuse only immediate owned CAS proof on cold serving reads

**EFFECTIVE in the measured cold serving loader.** A new proof flag is passed only by the manifest serving miss path. Successful normal CAS validates the digest of the exact bytes it returns; the immediate owned consumer can avoid a second full SHA. Nil-by-default status leaves other call sites unchanged. The UUID-file fallback, failed CAS branch and borrowed handle reads earn no proof. The old full hash on UUID fallback still precedes parsing and rejects mismatches. Diagnostics, bundle, GC, stored bytes, no-cache behavior and cache TTL semantics remain as before.

| Standalone exact native loader, 31 repeated rounds | Proof reuse / old | A/A |
|---|---:|---:|
| Packed JSON, 512 refs | .777× | .994× |
| Packed binary, 512 refs | .803× | 1.049× |
| Direct JSON, 16,384 refs | 1.013× | .984× |
| Direct binary, 16,384 refs | .937× | .941× |

First panel: packed 512-ref reads .835/.680× and direct 1.066/1.078×, with more timing noise. Independent longer paired rounds retained the packed gain and no significant direct-file downside relative to control. Allocation was essentially unchanged. Do not promote MA260's wider diagnostic preview or generalize these measurements to network serving.

Native owned/borrowed and scratch-store fallback controls preserve exact result, full digest checking and original error order. A locally unreadable packed record falls back to an exact UUID body or rejects a mismatch. Focused normal/race, signed large-range path, standalone build/vet and DF45 producer identity passed. See LR161 for proof-lifetime design reasoning.
