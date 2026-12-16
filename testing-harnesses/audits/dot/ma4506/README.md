# MA4506: a predicted three-range plan loses with a shared byte clock
Independent signed follow-up of the missing WaRP-style three-range plan from LR1100, with four worker slots and the same 80 MiB/s serialized byte clock. Exact byte outputs and charges in all five rotated repetitions of four plans, ordinary/race. Leaf requests 1/3/4/6 deliver 4,896,372 / 2,970,412 / 1,994,720 / 68,760 bytes.

| Injected request delay | Fused / three / four / six ordinary medians | Fused / three / four / six race medians |
|---|---|---|
| 25 ms | 134 / 89 / 75 / 56 ms | 147 / 97 / 77 / 55 ms |
| 80 ms | 200 / 146 / 127 / 167 ms | 203 / 153 / 132 / 169 ms |

At 25 ms, the model-preferred three-range plan loses to six on this signed loopback; at 80 ms a four-request group beats all other tested plans. This is not a refutation of WaRP's different service model or paper results. The observed shared-rate constraint and overlapping request delays cannot in general be represented as independent request times. Be explicit about lane constraints before using such an objective. No production setting, S3/network effect or untested global optimum claim.
