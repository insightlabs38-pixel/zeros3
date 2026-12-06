# Reproduction

Exact MA151 base source SHA-256 945e12c9aa2ed32f4769860812965e202c887b49ac232d7c06fdc9a939baec8f.
Selected source SHA-256 04d08af02ebf4f717ed990fb7240c1f6e13a5c44f842297822f147bd682646b6.
Use a scratch Go package; apply patches/selected.patch to the base only
for native qualification. Use harness/quantum91.py BASE quantum91_test.go
to generate the same-binary test clone and harness/prod91.py BASE OUT 256
for the fixed production-source candidate (gofmt, then compare SHA).
Add the MA151 recall151_test.go and lzrc151_test.go fixture helpers, plus
the preceding DF22/DF23 and MA149 test resets.

Run TestLR91QuantumMatrix/Refusal on the base with native91_test.go, and
TestLR91RawAndNativeHoldouts/MeasuredRetryCost with held91_test.go.
The matrix uses real native pack offload/recall in loopback over a standard
streaming HTTP proxy, including local sync and complete staged validation.
Nine ms is an artificial delay per direct range GET, not WAN RTT or a
service guarantee. In-process allocation includes the test endpoint and
proxy; the client-side cap is independently enforced in source.
Concatenate raw/matrix-NN in lexical order as matrix.log for stats91.py.
Go 1.27.0 linux/amd64, two workers, pinned CPUs; three rotated repetitions.
