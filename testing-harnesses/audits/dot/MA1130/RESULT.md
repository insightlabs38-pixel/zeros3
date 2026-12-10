# MA1130: standalone scoped root-charge patch, qualified on DF67/68

The [standalone patch](scoped-root-charge-df6768.patch) applies at zero fuzz to bare `12935983542a73d42cc53c696f36db25150b46e1`, engine blob `69fe59f69f83f946e624d04e9aa0627115785280`. It uses owned descriptor and offset capacities with a conservative allowance only for a previously validated single descriptor with **128–512 refs**, matching offsets, and at least 4 KiB of wire data. Everything else, FIFO, per-entry and total caps, and the wire format retain stock behavior. The narrower guard is deliberate after [LR423](../LR423/RESULT.md) and [LR424](../LR424/RESULT.md).

Native stock-route verification returned **72 exact signed ranges in each of normal and race**, deep Verify passed, no root reads fell back, and strict producer identity passed. The sixteen calibrated 128-reference roots plus wrappers charged 148,032 B total at unchanged 4 MiB. Real persisted boundary controls yielded:

| Refs per manifest-root descriptor | Stock charge B | Clean candidate charge B |
|---:|---:|---:|
| 127 | 27,320 | 27,320 |
| 128 | 27,530 | 8,804 |
| 256 | 53,642 | 15,741 |
| 512 | 105,878 | 29,821 |
| 513 | 106,082 | 106,082 |
| 1,024 | 210,326 | 210,326 |

The mixed [MA1129](../MA1129/RESULT.md) result used the 128-reference shape, for which the final allowance is unchanged. This standalone artifact establishes correctness and eligibility, not a further throughput or workload-wide RSS claim. Do not blindly stack with the independent forward FIFO patch: MA1132 is its explicit composition check. Audit branch only.
