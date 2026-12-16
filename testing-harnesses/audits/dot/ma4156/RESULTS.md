# MA4156: historical ZN7 cold-read cost survives the cache correction

DF110/111 owner aad58753eed8bee18da5e77d9fccb7a55d18a853.
All 216 measured request classes and 18 admission rows agree normal/race.
For each family/cache state, signed latest and verified archived versions
returned exact bytes. 0 versus 32MiB verified chunk cache, both other caches
disabled. Preserve earlier partial refusal as evidence of mixed temperature.

The actual historical object represented by ZN7 is index 1 (not the newest signed
object), in two of the three model families. Relative to CDC, twelve cold 4KiB
requests for it fetched **1.196→6.886MB Pythia** and **1.116→7.211MB OLMo** of
measured pack bytes. With ZN7 disabled the same Pythia index uses 3.088MB on its
generic delta, OLMo stays CDC. Cold 128KiB requests on the ZN7 history used
8.924MB and 9.785MB, versus CDC 2.817MB and 2.782MB. Whole cold is
2.055 vs 1.573MB Pythia and 2.520 vs 1.573MB OLMo.

Verified chunk caching reversed some comparisons, but not the small-range loss.
After the scripted 4KiB requests, warm 128KiB ZN7 ranges needed only
0.241MB Pythia and 0.360MB OLMo, versus 1.748 and 1.597MB CDC. Later ZN7
512KiB reads observed zero backing bytes with 221/336 verified chunk hits.
A warm zero is not a zero-cost decode or a cold equivalence. The measured
bytes are at the application pack interface, not block-device traffic or p95.

Keep existing storage results (Pythia 23%, OLMo 13% physical saving, Smol
unchanged). Do not generalize the archive-mode gain to cold tiny-read serving.
Next isolate container piece geometry from base-file reads on the exact same
selected representation.
