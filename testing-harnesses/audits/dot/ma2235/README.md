# MA2235: Reuse one bounded upload buffer for singleton offload proofs

For eligible objects with one pack and <=2 MiB (also within the ordinary single-PUT limit), prepare the full digest and verified read index from the same data already needed for PUT. Validate the pack before sending it and discard the body buffer when PUT returns. The normal independent origin HEAD and full remote readback, pack index/record proofs, and sidecar/stub validation are retained. Larger or bundled objects take the original path.

Five interleaved pairs in each actual raw, LZRC, and mixed bundled lane, with independent clones and origins. All 30 applied artifacts matched the stock sparse stub and sidecar file digests. Current objects and actual offloaded LZRC history read back exactly after reopen; verified and fetched origin bytes matched stock.

| Lane | Buffered objects | Local bytes stock → candidate | Paired wall |
|---|---:|---:|---:|
| Raw singletons | 12 | 47,138,099 → 11,792,453 | 0.959× |
| LZRC singleton | 1 | 4,737,000 → 1,558,680 | 0.960× |
| Mixed bundles/singletons | 4 of 7 | 47,138,099 → 35,346,454 | 1.000× |

These are logical bytes supplied by pack files during measured phases, not claimed physical SSD bytes. Wall/heap signals were much smaller or mixed. Mixed reduction comes from eligible singleton paths; actual multi-member bundles were untouched. MA2236 qualifies the clean bounded singleton separately.
