# DF115 state

DF115_COMPLETE DF116_COMPLETE DF115_DF116_INTEGRATED

- Owner token: released (was df115-0ebcaca7162a; integrator). DF116 token df116-caaf27650dfc released at DF116_READY.
- Baseline: research/next 19eb389ce10e6dc48ac7e71e9ba50af748287a9d (DF114_COMPLETE), agreed with DF116.
- Candidates: DF115_READY 6f7679a3 (research/df115), DF116_READY 669d3241 (research/df116 591219a5).
- Tested SHA: 6b9d6732f3aea044a92d41ec718196c0e179a7c9 (research/df115-116-integration). Commits after it change only DF115/DF116
  STATE and raw/qualification.txt.
- Lanes on the tested SHA, once each: validate.sh fast PASS; validate.sh authority (non-race) PASS: authority lane
  strict 2594 selected, 0 failing; native lane 125 selected, 0 failing (raw/qualification.txt).
- Lease: released at closure (DF115 integrator, DF116 contributor).
- Published: research/next fast-forwarded (non-forced) to the closure commit.
- Remaining work: none. Closed research and measured negatives: README.
