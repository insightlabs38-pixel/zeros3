# DF5 reproduction

Build the test executable before timed measurement. Use targeted Linux
tests and an otherwise idle host.

```sh
GOMAXPROCS=2 go test -c -o /tmp/zeros3-df5.test .
GOMAXPROCS=2 /tmp/zeros3-df5.test -test.v -test.timeout=5m \
  -test.run '^(TestDF5(IncumbentCompiledRepair|ScopedCompiledRepair|MetadataLastControl|DiscoveryMatchesBruteClosure|ScopedStreamRefusesInvalidBody|ScopedMultiBaseSnapshot)|TestAuthorityRepairPaths|TestGF8CompiledSnapshotRepair)$'
GOMAXPROCS=2 ZEROS3_DF5_SCALE=1 /tmp/zeros3-df5.test -test.v -test.timeout=5m \
  -test.run '^TestDF5DiscoveryScale$'
```

The scale test copies already acknowledged native manifests at 64, 1,024
and 8,192 aliases, then compares exact discovery outputs across reversed
orders. Its process I/O reports warm filesystem reads through the real
namespace and authority stores. No physical cold-cache claim follows from
the scale result. The [confirmation protocol](CONFIRMATION.md) gives
fixture provenance and frozen authentic lanes.
