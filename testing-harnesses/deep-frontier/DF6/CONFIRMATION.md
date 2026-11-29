# DF6 frozen independent comparison

Use the independently registered findutils and libpng histories, with all
three original Arch packages and two separate verified downloads. Run
the first two releases and the complete history. The read corpus is the
same deterministic signed whole, HEAD, 4 KiB and 64 KiB query trace for
every native arm. Record the actual page eviction before the first round.
The first round warms during use. The second reverses query order.

Compare native CDC, the existing archive optimizer, generic compiled wire
patch, projected modeled or explicit Zstandard with the existing outer
restoration delta, and the same projection where DF3 selects its internal
bases. Include the prototype with compressed-source nominations for the
full history. Independent Zstandard patch-from uses levels 3 and 19 and
retains the smallest verified patch with its complete raw basis.
It supplies a standalone whole-reconstruction comparator. Each signed
arm verifies the original bytes, authorized graph and physical allocation
through snapshot retention, pruning and reopening. Record native compiler
refusals instead of widening resource or memory limits on confirmation.

The development contenders are frozen at this commit. Prototype tape
residuals and fragments remain development diagnostics because even the
closest pair did not clear the measured complete closure budget. Retain
their costs alongside the actual native independent comparisons.

```sh
df6=testing-harnesses/deep-frontier/DF6
bash "$df6/fetch.sh" confirm /tmp/zeros3-df6-confirm-a
bash "$df6/fetch.sh" confirm /tmp/zeros3-df6-confirm-b
GOMAXPROCS=2 go test -c -o /tmp/zeros3-df6.test .
GOMAXPROCS=2 ZEROS3_DF6_CONFIRMATION=/tmp/zeros3-df6-confirm-a \
  /tmp/zeros3-df6.test -test.v -test.run '^TestDF6IndependentHistories$' -test.timeout=14m
GOMAXPROCS=2 ZEROS3_DF6_CONFIRMATION=/tmp/zeros3-df6-confirm-b ZEROS3_DF6_REVERSE=1 \
  /tmp/zeros3-df6.test -test.v -test.run '^TestDF6IndependentHistories$' -test.timeout=14m
```
