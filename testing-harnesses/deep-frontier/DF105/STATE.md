# DF105 state

DF104_COMPLETE DF105_COMPLETE DF104_DF105_INTEGRATED

- Owner token: released (was df105-786fb4c43c00; DF105 odd integrator and sole publisher; DF104 even contributor).
- Baseline: research/next fd67455d9c279035b245be27afa2ca89ae38c463 (DF103_COMPLETE, engine tree d2829c31).
- Lease: released 2026-12-15 at closure. DF104's lease was released at DF104_READY (06:24:06Z).
- Tested SHA: 5dfb69ed5c0cff51b2413b8e82ab2a0bdd9655d2 (research/df104-105-integration: DF105_READY cc37f3ea7 + DF104_READY
  352ead7c6 + FB10 test adaptation). Commits after it change only DF104/DF105 state and report files.
- Lanes on the tested SHA, once each: validate.sh fast PASS; validate.sh authority PASS (retire-all and native lanes, strict,
  0 unexpected skips, 0 failing). Not run: authority-race, broad race, root-qualify/full root, qualify/all/normal.
- Published: research/next fast-forwarded (non-forced) to the closure commit.
- Remaining work: none. Future research: IDEAS.md.
