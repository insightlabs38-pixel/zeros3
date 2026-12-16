# MA4170: exact raw-pack sampling without a per-record prefix array

Native ordinary/race agree on 1,632 coordinate cases, 84 actual sealed/open
sample passes (text, random, mixed; 7 budgets and 2 block options), and all
three existing DF72 repack/maintenance regression groups. Estimates match
bit-for-bit, including exhausted budget, and sampled bytes/errors match.
Independent hosted geometry oracle also agreed on 2,410,259 vectors.

Indexing-only, eight iterations median across six interleaved rounds, all
four tiny-record geometry families:

| Entries | Per-record prefix array | Bounded sorted draws |
|---|---:|---:|
| 65,536 | 4,194,432 B | 128 B |
| 262,144 | 16,777,344 B | 128 B |

No whole-sampler timing claim. The isolated control charges prefix-sum
construction but the sorted-draw control starts from an already-known
total. [MA4184](../ma4184/PLAN.md) charges all work on both arms, folds the
candidate's count into existing record filtering, and compares end-to-end
actual native-pack selection. This is a tested prototype, not a default patch.
