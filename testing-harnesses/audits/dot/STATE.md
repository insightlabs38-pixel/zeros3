# ZeroS3 Dot research state

- LR37 closed NEGATIVE_WITH_EVIDENCE on the general cache-compression gate, 2026-12-05T11:23:57Z. One of three wide native holdouts saved a 4 KiB block. Keep exact scale code as an experiment; separately retain same-format loader patch.
- Same-format native cache loading at 131,072 rows took 64.94 to 48.69 ms and 43.08 to 30.49 MB allocated in five pairs; cloned real stores kept identical plan and warm read counts.
- Pin DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43. Latest upstream observed fa57fbe5ea07013ee4e0b216cb113196bd9cc0ed. Next MA57: candidate sets, reference accounting and evaluator/placement hot paths from line 89564 or its equivalent on the newest closed pin. No lease claimed.
