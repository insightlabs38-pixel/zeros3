# DF113 state

DF112_COMPLETE DF113_COMPLETE DF112_DF113_INTEGRATED

- Owner token: released (was df113r-dc838112eaf8; prior df113-a9e504b776c1). Integration token dfi113r-8079de7883ea: released.
- Baseline: research/next aad58753eed8bee18da5e77d9fccb7a55d18a853.
- Candidates: DF113_READY 783851e5 (engine a5b1de45), DF112_READY 714821ad (engine 88285fbf).
- Tested SHA: 871b634a3b9ccfa04964baf259e12a6a6299e567 (research/df112-113-integration). Commits after it change only
  DF112/DF113 state and report files.
- Lanes on the tested SHA, once each: validate.sh fast PASS; validate.sh authority PASS (authority lane strict 2583
  selected, 0 unexpected skips, 0 failing; native lane 123 selected, 0 failing). A first authority attempt on
  de236884 failed 2 tests of this batch in the retire-everything lane (fixed, raw/qualification.txt).
- Lease: released at closure (DF112, DF113, integration).
- Published: research/next fast-forwarded (non-forced) to the closure commit.
- Remaining work: none. Future research: IDEAS.md.
