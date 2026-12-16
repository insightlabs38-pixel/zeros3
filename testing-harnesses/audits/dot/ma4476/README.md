# MA4476: warm parsed metadata lowers absolute Bloom demand; whole reads add calls, not bytes
Use the MA4474 stock and candidate physical stores and the same pristine reader. The representation metadata is warmed in a shared parsed-recipe cache. Source component data is still authenticated through a fresh native source per read. Every 64-byte header and whole reconstructed object matched the independently obtained signed response, ordinary and race.

| Real table | Warm 40 headers, bytes | Whole source bytes (both) | Whole ReadAt calls |
|---|---:|---:|---:|
| Dispersed | 20,997,760 → 524,944 | 30,697,446 | 7,397 → 7,436 |
| Clustered | 11,986,280 → 299,657 | 42,884,593 | 10,126 → 10,165 |

This is exactly 40× smaller for the warm header batches, with the same 40 source calls, and 39 more source calls for whole reads at identical source bytes. Component-source demands are not physical disk reads, remote calls or end-to-end timing. Cache pressure and actual deployment mix still control the decision. The prior MA4474 full fixture store allocated +1.27%.
