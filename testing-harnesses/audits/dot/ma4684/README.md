# MA4684 complete: real Go heap for surviving namespace replies

Used the actual Go DTO declarations from the DF121/122 owner. The
runtime matched 88 B per outcome and 48 B per reply header before
variable fields. All seven fixture classes matched initial wire on
round-trip, including structured errors, Unicode, escaping and sparse flags.

Median retained heap for a full fixture with 256 cached runs:

| 512 results/run | Typed stock A | Encoded | Typed stock A2 |
| --- | ---: | ---: | ---: |
| Done | 18.82 MB | 12.58 MB | 18.87 MB |
| Unchanged | 18.82 MB | 14.68 MB | 18.87 MB |
| Mostly skipped | 12.77 MB | 2.62 MB | 12.78 MB |
| Mixed | 19.22 MB | 12.58 MB | 19.28 MB |
| Errors | 26.69 MB | 18.87 MB | 26.76 MB |

At 32 successes/run the result was 1.18→0.79 MB. One error per run
reversed the saving (about 45→49 KB). Encoded retention allocated
nothing on cached in-memory replay. This is not network latency.
The initial setup allocation is not a fair send comparison: only the
encoded arm marshaled initial replies in this experiment. [MA4690](../ma4690/PLAN.md)
balances that cost, with no production patch or durability change.
