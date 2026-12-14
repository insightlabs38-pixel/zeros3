# MA2925 · Deterministically release grouped authority handles at Store.Close

MA2922's real callback stopped at its expected-close assertion:
closed Store still held grouped handles. Store.Close drains other
stores and caches but does not close the authority log. Verify
against retained Go objects (so GC finalizers cannot make the
check nondeterministic), without changing operating-system limits.

Try a narrow grouped teardown after the representation queue is
drained: serialize with publication, acquire the group writer
lock, permanently mark the handle index closed, close only its
own files and prevent stale reloads on the same object. Freshly
opened stores and all authority on-disk history remain untouched.
Compare stock/cleanup on a safe synthetic 256-group ext4 fixture
and test interrupted reader races ending at clean close; confirm
independent reopens and exact signed bytes. Focused validation
only. No artificial system exhaustion or deployment testing.

The [Go os.File lifetime docs](https://pkg.go.dev/os@go1.27.5#File.Fd)
and [runtime.KeepAlive docs](https://pkg.go.dev/runtime@go1.27.5#KeepAlive)
explain why a finalizer is not a deterministic Close receipt.
Ordinary process exit and a retained Store object are different
cases; the test concerns latter objects inside a long-lived process.
