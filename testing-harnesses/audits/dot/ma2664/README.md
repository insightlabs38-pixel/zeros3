# MA2664: prefetch admission under tight page budgets

Take LR780's budget-aware range idea through native remote fills.
Page-align ranges, and suppress gap overfetch for a window if the merged
set would not fit the current budget. A later small range can still fit
after a refused oversized group. Demand still verifies its exact bytes.

Controlled loopback: on a 64 KiB speculative budget, a sparse merge went
from three demand GETs to three prefetched GETs, with the same 49,152 B.
A later small range moved one of two GETs to prefetch. A useful merge
and a partial tail page kept the same one GET and byte count. Two stock,
two trial, and the targeted trial race run passed, including DF88 drain,
short responses, settlement, and warm restart.

**No default change.** On real cold packs, 384 signed curl/nginx range
responses (128/512 KiB cache, cold/repeat passes, two runs per arm) were
all exact. Request and wire-byte totals were identical in seven of eight
lanes; nginx/128 KiB cold varied between 21–22 GETs and 844–909 KB on the
trial versus 21 and 860 KB stock. The controlled gain shifted wait work,
not total GETs, and did not demonstrate a robust win on this holdout.

Base MA2658 `344741835c6bc6940fc14c92275758a88a195155`. The supplied
patch is a separate experiment. Use `run-geometry.sh` for geometry/race.
For the signed follow-up, put `signed_holdout_test.go` beside the same
root tests and set `MA2664_ARM=stock|trial`, `MA2664_CURL` and
`MA2664_NGINX`, and run `go test -short -v -run '^TestMA2664SignedPackHoldout$' -count=2`.
