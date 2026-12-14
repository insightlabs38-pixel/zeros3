# MA3265: One logical hedge can make five transport attempts

Keep the valid owner GET held on loopback, and inject 503s only
on the alternate range. Compare the stock logical hedge retry
budget against a one-attempt trial. Eventual bytes were exact;
the table counts actual alternate HTTP attempts, not payload
bytes or a serving latency percentile.

| Injected alternate failure | Stock | One-attempt control |
| --- | --- | --- |
| Every attempt fails | 5, then wait for original | 1, then wait for original |
| First attempt fails, next succeeds | 2, answers before original | 1, waits for original |

Normal and race produced identical observations. Each arm charges one logical 16 KiB hedge. Failed 503s do not
carry page payload, so five attempts do not imply five times
the page bytes. The ordinary direct demand GET still recovers
from one 503 in two attempts with the trial enabled.

Do not replace the default retry policy with a universal
single-attempt limit from this witness: it cuts persistent-error
traffic but gives up a real early answer on transient failure.
The independent exact-range coalescing patch keeps the original
retry behavior. Reproduce with `bash ma3265/run.sh`.
