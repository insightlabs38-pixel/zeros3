# LR97 reproduction

Use MA159 cumulative source (e8f8f0ee…70b62) and Go 1.27.
In scratch, generate lanes.go with src/gen.py and add MA159's
fixture and error test support. The fused proof helpers already
exist in the selected engine. Use bursts_test.go for the initial
slot/credit comparison, then independently replace it with
admission_test.go.fixture or strict_test.go.fixture. The latter
collects process CPU on Linux; it is not production code. Use
separate runs at GOMAXPROCS=2 and 4 and a 28 MiB GOMEMLIMIT run.
Run TestLR97IndependentFailure under race with the test support.

For actual SharedOpen, build baseline and the generator-produced
preview separately. Include MA159 open_test.go and LR97
shared_test.go, use the same prepared MA159_STORE and alternate
TestLR97ConcurrentSharedOpen binaries on a pinned pair/group.
Do not apply the preview to the selected chain.
