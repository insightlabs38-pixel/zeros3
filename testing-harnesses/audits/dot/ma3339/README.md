# MA3339: reuse checked transaction-magic hints on DF103

**Qualified as a standalone patch, not landed on the owner.**
Owner `fd67455d9c279035b245be27afa2ca89ae38c463`,
candidate engine blob `c5310ce85f79b5beec90477f6818305647463243`.

The checked segment hash sees record bodies before transaction
discovery would separately probe their prefixes. Retain eligible
positions on the discovery scan only; continue to read and
authenticate complete candidates. A previously cached ordinary
scan has no hints and retains the stock prefix probes. No format,
durability, authentication, or valid-prefix rule changes.

Seven focused groups passed ordinary and race; the native
instrumented check agreed on 77 ordinary and 68 race units
across the indexed and cached-fallback paths. This includes shared
recovery and unconfirmed-unit controls. The exact patch applied
and reversed byte-for-byte; both Linux builds passed.

[MA3328](../ma3328/README.md) measured 449 fewer independent prefix
reads at about 2 KiB extra allocation on the previous owner.
That is work-count evidence, not a whole-open timing claim.
