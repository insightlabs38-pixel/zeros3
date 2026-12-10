# MA765: Borrowed journal validation view — HOLD

Base: closed DF63 ed7845dbe22cbea82ff60203d6208f77333a4e24; Go 1.27.0, Linux amd64, GOMAXPROCS=2. Verification still computes every existing checksum and geometry/sequence check; only a resident group in validate-only mode is borrowed until Discard. Writer, replay ownership and format are unchanged.

Nine interleaved trials in one binary, candidate/control ratios (process CPU, allocated bytes): real one-record groups 1.017/0.991; native 32-record regrouping 0.985/0.898; over-buffer group 0.947/1.000; flat 0.998/1.000. CPU ratios are noisy; no latency claim. Only the synthetic regrouping passes the allocation gate. Predeclared retention required at least 8% CPU or 5% allocation on two grouped shapes; do not port.

All four shapes passed full scanner parity and callback/keep/prefix controls in the rerun. The first attempt missed a required test-only tmp directory for native regrouping; no measurements from that attempt were used. Build by placing ma765_test.go into the DF63 root, applying instrument.py to a scratch copy (adjust source path), and pointing MA765_NAMES to the MA724 name fixture. The matrix is unmodified. Code preserved only as experiment, not as a proposed patch.
