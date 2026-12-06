# MA143: reuse source readers without adding default per-record dispatch

**EFFECTIVE for source-pack opens; choose the refined source-reader patch.** Preferred base: MA142 on closed DF44. Exact selected hash in raw/refined-hashes.txt. Branch-root files remain unchanged.

Packed carry now supplies the existing verified or private raw reader with an optional last-pack handle. Preparation workers own and close their own readers; the caller's separate private reader covers serial staging and dictionary sampling. A nil callback keeps the original one-pointer compressor-worker shape, dispatching once per window. No default loose-reader policy or configured adaptive window changed.

| Source case | Previous opens | Handle-aware |
|---|---:|---:|
| One pack, 96 parallel raw/verified records | 96 | 3–4 |
| Four grouped packs, 384 parallel raw/verified records | 384 | about 10–15 |
| Four grouped packs, serial dictionary sampling + staging | 512 | 8 |
| Four alternating packs | 384 (parallel) / 512 (serial) | near-original |

The 180-trial source grid verified identical pack IDs and ordered record bytes; the serial wide grouped case emitted two actual dictionary records. A 72-trial warmed paired follow-up did not reproduce the initial wide serial timing penalty (1.048× paired regular-GC and 1.005× no-GC wall). Source replay also included semantically exact raw-deferred staging, which still refuses to publish a staged pack with a corrupted record. No whole-engine CPU/network claim.

Nil-reader controls preserve the old worker type in the refined code. Same-binary regular-GC pairs were **1.000× tiny and 1.026× wide**, with identical allocations within measurement noise. No-GC estimates were less stable (1.086× / 1.160×); cache or low-GC deployments should recheck. Actual paired output SHA stayed identical. Retain the initial per-record-dispatch variant as an unselected control.

**Native exactness:** authenticated local loopback offloaded eight packs, staged 135 distinct source records as a valid identical pack and reopened all objects. Corrupt/deferred-raw, preset fallback, replacement proof, order, relocation and crash checks preserved. An existing race in the DF35 test callback reproduced on the predecessor; the separate test-only atomic-counter patch and original logs are preserved. It is not part of the selected engine diff. See QUALIFICATION.md.
