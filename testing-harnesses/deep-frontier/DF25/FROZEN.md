# DF25 frozen rules (committed before the dev A/B results were read)

Candidate: residual copies (XD envelope version 3, store feature `xd3`) tried in every delta frame by the
default encoder, kept per frame only when the frame's payload is strictly smaller. Control: the same
binary with `noResidual` (exact COPY/ADD programs, the DF24 incumbent's envelopes byte for byte).

Measured per family on materialized stores after optimize + gc + repack + compact, then moved to the
cold tier and recoded (`repack -tier cold -recompress -record-blocks 64`); allocation excludes the
disposable `plan-cache/`. Lanes: mixed and archive profiles, default policy otherwise.

Keep residual copies in the default only if, on the dev families:
1. no family's cold allocation grows by more than 0.5% against the exact control (either profile);
2. at least one binary family's cold allocation falls by at least 5% (either profile);
3. optimize CPU is at most 1.5x the control on every family of at least 1 MB logical;
4. every store deep-verifies.

Holdout (run once, after this file is committed, with no change to the candidate): caniuse JSON, .tgz and
SQLite, sed tar and .tar.xz, busybox (C, musl) ELF. Rules 1, 3 and 4 must hold; the busybox gain is
reported as measured. A material change to the candidate after the holdout relabels it as dev.
