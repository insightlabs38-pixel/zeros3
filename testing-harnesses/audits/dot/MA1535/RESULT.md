# MA1535: native demand-priority controls over a paced range origin

Follow-up to [LR518](../LR518/RESULT.md). Native Go range client,
actual signed HTTP requests, loopback endpoint with a shared payload
pacer and response delay. FIFO, strict small-read priority and max
four small admissions between bulk admissions ran with the same
eight remote slots. No change to production code, prefetch, cache
charge, persistence, or endpoint limits. This is not measured WAN.

Every arm returned all 88 request byte strings exactly and the
same 44,302,336 transfer bytes. Three rotated pairs per trace.

| Shape | Policy | Paired small p95/FIFO | Paired total completion/FIFO |
|---|---|---|---|
| Fast burst | strict small | .37 / 1.37 / 1.22 | 1.00 / 1.51 / 1.72 |
| Fast burst | share four | .45 / .43 / .44 | 1.05 / 1.00 / 1.00 |
| Metered stagger | strict small | .17 / .33 / .21 | 1.20 / 1.32 / 1.22 |
| Metered stagger | share four | .89 / 1.09 / .99 | 1.00 / 1.13 / 1.07 |

Share-four is attractive only in the burst case and does not move
the staggered tail reliably. Strict priority reproduces the modeled
staggered-trace slowdown and can also regress on the fast lane.
**No default change.** Test any future demand-aware admission under
real traces and an explicit bulk-completion guard.
