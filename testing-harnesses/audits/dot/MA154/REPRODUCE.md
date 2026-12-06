# Reproduction

Base SHA-256 56266bd7406e1395cdff76cc208225b42bfa52cff4cb2b3865ab5769d5f218f
(MA152); selected 5ca732d02ed1015542b337981442616199cad55e9367844547866f0332475.
Apply patches/selected.patch in a scratch package only. To regenerate,
use front154.py BASE OUT frontproof, then gofmt and compare source hash.
Use native154.py BASE variants154_test.go lab and front154.py BASE
front154_test.go lab for the test-only controls. Add encode154_test.go,
rotate154_test.go, and sequence154_test.go. Point MA154_REAL_INPUTS
at the exact LR92 rejected-window corpus built with challenge92.py.
Some retained/new modes allocate large real matchers by design.

Use TestMA154EncodedParity and TestMA154RetainedAfterReject, then
BenchmarkMA154, TestMA154RotatingCodec and TestMA154RejectedSequence.
Cold means a new compressor; warm means one already used for a native
record. Match case order rotates across exact saved fixture bytes.
Join raw split logs lexically; stats154.py handles Go benchmark logs and
rotateStats154.py the plain rotation/sequence outputs. Go 1.27.0,
linux/amd64, two threads, pinned CPU mask.
