# DF145 state

- Status: ACTIVE. Owner token df145-672d7cac98fc. Lease expires 2026-12-23T08:32:20Z (renewed at checkpoints). Contributor slot 2; DF147 integrates.
- Baseline pin: research/next f668c49236441474132e17cf0bc7d65d3a42db9d (DF140_COMPLETE DF141_COMPLETE DF142_COMPLETE DF143_COMPLETE
  DF140_DF141_DF142_DF143_INTEGRATED, lease released), tested source 69051abf, engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.
- Recovery: none needed. DF141 is READY, released and integrated in the pin.
- Done: source reading; design cost simulation (code/design.go.txt, raw/design-dev.txt). Choice: content-defined path-copied tree of row nodes in the CAS, root record with an inline tail and the hash states.
- Next: implement in zeros3.go, zeros3_df145_test.go; then measure against the pin.
