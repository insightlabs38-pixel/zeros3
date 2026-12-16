# MA4302: measure physical manifest-read locality in a signed LIST page

MA4292 only changes descriptor reacquisition and scratch, not pack
read call geometry. Measure whether 512 verified manifest records
from real signed pages are adjacent when processed in namespace order
or after rearranging a bounded look-ahead window by physical pack.
Model only scheduling/demand from actual immutable pack locations.
No source authentication, API ordering, pack policy or error path changes.

Use dense object writes sharing their data, interleaved segment
placement, and unique payloads with gaps. Also seed a fraction of the
verified manifest cache. Check signed XML exact count and output before
any geometry claims. Compare exact consecutive runs and explicit
4 KiB gap tradeoff (including header bytes, per-run and decoded caps).
This is not device I/O measurement. Only prototype merged native reads
if a robust gain remains without large read amplification.
