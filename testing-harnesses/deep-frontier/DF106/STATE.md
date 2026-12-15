# DF106 state

DF106_COMPLETE DF107_COMPLETE DF106_DF107_INTEGRATED (integrated by DF107; tested SHA d259cf504, validate.sh fast PASS,
validate.sh authority PASS: testing-harnesses/deep-frontier/DF107/raw/qualification.txt). Lease released.

At DF106_READY:

- Owner token: released (was df106-149a09bdec16; DF106 even contributor; DF107 is integrator and sole publisher).
- Baseline: research/next b82b981af56f90bbc8201e3eb055948b738b2ffa (DF104_COMPLETE DF105_COMPLETE DF104_DF105_INTEGRATED).
- Candidate: 52f2bf7d921513bf264ca864107b8c64dbc0db7d (research/df106). Commits after it change only DF106 state and
  report files.
- Lease: released at DF106_READY.
- Receipts: validate.sh fast PASS, validate.sh authority PASS on the candidate, once each (raw/qualification.txt).
- Interface changes: none to authBody/authCtx/pieceSeq/caches/record or envelope formats; new private
  authDeltaBody.execRaw/blobFull/raw cursor/rawOps and xdCountOps. Generated: Source map, rgProducerSums O/P,
  rgProducerSource (regenerate after the DF107 merge; README).
- Remaining work: none. Future research: IDEAS.md.
