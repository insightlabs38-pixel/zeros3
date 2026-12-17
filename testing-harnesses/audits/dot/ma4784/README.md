# MA4784 complete: signed Retry-After obeyed within an existing budget

Experimental pinned DF123/124 client only. Local signed test
transport, real one-second minimum wait for each reply mode.
Parse numeric/date hints, reject malformed/ambiguous hints as
guidance, decline over-cap or beyond-deadline waits. The two-second
cap is a test policy, not a provider or production recommendation.

| Case | Requests | Final status |
|---|---:|---:|
| One-second hint, enough time | 2 | 200 |
| Same hint, 80 ms deadline | 1 | 503 |
| Hint over local test cap | 1 | 503 |
| No hint on replay-safe request | 2 | 200 |
| Commit, regardless of hint | 1 | 503 |

Normal and race matched for buffered and streamed calls. Terminal
503 body remained intact when declining a wait. No extra attempt
budget, commit replay, or semantics change beyond the experiment.
Neither this single-client test nor [LR1158](../lr1158/README.md)
selects a default without shared-overload and compatibility data.
