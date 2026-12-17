# DF107 state

DF106_COMPLETE DF107_COMPLETE DF106_DF107_INTEGRATED

- Owner token: released (DF107 odd integrator and sole publisher; DF106 even contributor).
- Baseline: research/next b82b981af56f90bbc8201e3eb055948b738b2ffa (DF104_COMPLETE DF105_COMPLETE DF104_DF105_INTEGRATED).
- Candidates: DF107_READY 6bbfb2418 (engine bcc5252de), DF106_READY 2392cf5ef (engine 52f2bf7d).
- Tested SHA: d259cf504508db6e753f8501fd03e5bbcea9b55d (research/df106-107-integration). Commits after it change only
  DF106/DF107 state and report files.
- Lanes on the tested SHA, once each: validate.sh fast PASS; validate.sh authority PASS (retire-all and native lanes,
  strict, 0 unexpected skips, 0 failing). raw/qualification.txt. Not run: authority-race, broad race, root-qualify.
- Lease: released at closure (both).
- Published: research/next fast-forwarded (non-forced) to the closure commit.
- Remaining work: none. Future research: IDEAS.md.
