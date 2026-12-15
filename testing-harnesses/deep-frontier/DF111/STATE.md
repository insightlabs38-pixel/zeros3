# DF111 state

DF110_COMPLETE DF111_COMPLETE DF110_DF111_INTEGRATED

- Owner token: released (was ; DF111 odd integrator and sole publisher; DF110 even contributor).
- Baseline: research/next a3312015460ea99e451a681aafd875b38edab760 (DF108_COMPLETE DF109_COMPLETE DF108_DF109_INTEGRATED).
- Candidates: DF111_READY e716de653 (engine fc7ccd675), DF110_READY e5b271ab4 (engine 7f0625f63).
- Tested SHA: ee9a1a71bd88287f74502747e8bec5688c273ec2 (research/df110-111-integration). Commits after it change only
  DF110/DF111 state and report files.
- Lanes on the tested SHA, once each: validate.sh fast PASS; validate.sh authority PASS (authority lane strict 2573
  selected, 0 unexpected skips, 0 failing; native lane 121 selected, 0 failing). A first fast attempt on 521a744c2
  failed on the source map (fixed). raw/qualification.txt.
- Lease: released at closure (both).
- Published: research/next fast-forwarded (non-forced) to the closure commit.
- Remaining work: none. Future research: IDEAS.md.
