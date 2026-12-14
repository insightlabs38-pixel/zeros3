# MA3282: A verified-span door mark restores the narrow signed cohort

Run the current grouped-hedge engine against the [trial](deferred-verified-span-trial.patch)
with the ordinary serving chunk cache enabled. Before a successful
remote partial read, the trial looks at the existing door but does
not mark it. The successful same authenticated span marks the door,
so a later sequential read can still promote. Local reads,
authority paths, cache ownership and full-body checks are unchanged.

| Held speculative-owner fixture | Existing grouped build | Deferred door |
| --- | ---: | ---: |
| Exact 4 KiB signed readers finishing before original release | 1/16 | 16/16 |
| Origin response body bytes before the later warm read | 114,688 | 49,152 |
| Origin response body bytes including that later warm read | 114,688 | 114,688 |

The 64 KiB expansion moves after the burst; it does not disappear if
the later read needs it. With the serving chunk cache disabled,
the exact-span control stayed 16/16 early and 49,152 total body
bytes in both arms. Across normal and race the 408 signed responses
match exact bytes and Content-Range. The origin is authenticated
over loopback; the owner is deliberately staged, so this establishes
order and byte accounting, not a provider p95 gain.

Do not adopt the lab switch. [MA3284](../ma3284/PLAN.md) prices
natural same-span, distinct-span, serial, and spread requests with
no manually held owner and actual front-end signed ranges.
