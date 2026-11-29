# DF7 frozen independent comparison

The [confirmation registry](confirmation.json) pins the original BF16
SmolLM2-135M weights and GPT-2 small x21 rank-0 FP32 Adam first and
second moments and master weights. Use the same releases and exact
samples on a second independent download. Neither lineage
contributed data to tuning. The initial feasibility probes inspected
file headers and inert optimizer metadata only.

For each lineage, test the first two, three and all four checkpoints
with native CDC, allocation- and access-priced archive, existing
ZN7, compact ZN7, and exact native candidate materialization from
the mixed and detached-prefix oracles. Report fixed nearest and
oldest as oracle ablations. Compare original allocated bytes, then
snapshot-pinned and pruned allocations. For a surviving dependent,
also measure native standalone rematerialization, including readback,
staging and carry writes. Report both the sampled payload and closure
price. Keep exact signed status and bytes for HEAD, 4 KiB and 64 KiB
tensor-local ranges, and whole content. Evict local pack pages before
the first trace. The first trace starts with HEAD and varies tensor
ranges before whole reads. The second trace reverses queries. The
coalescer and verified cache opt-ins are off. Use packed byte receipts
and CPU, allocation and per-request latency evidence together.

Measure fixed numeric lanes and row-shift controls without using the
results for feedback. The partial representation uses candidate masks
for sign/exponent only, a quarter and a half of the source's mantissa.
The sign/exponent-only lane can also select source regions by priced
native payload gains for its candidate dependent or cohort. Price the
whole resulting immutable closure. The exhaustive search is exact for
the generated candidates and explicit compact-file cost model.
Compare to actual native pack allocation. Real profiles or read costs
serve as evidence after selection and are not hidden in that oracle.

```sh
df7=testing-harnesses/deep-frontier/DF7
python3 "$df7/sample.py" confirmation /tmp/df7-confirm-a --expected "$df7/confirmation.json"
python3 "$df7/sample.py" confirmation /tmp/df7-confirm-b --expected "$df7/confirmation.json"
python3 "$df7/profile.py" /tmp/df7-confirm-a "$df7/confirmation.json"
GOMAXPROCS=2 go test -c -o /tmp/df7.test .
GOMAXPROCS=2 ZEROS3_DF7_CONFIRMATION=/tmp/df7-confirm-a \
  /tmp/df7.test -test.v -test.run '^TestDF7IndependentHistories$' -test.timeout=15m
GOMAXPROCS=2 ZEROS3_DF7_CONFIRMATION=/tmp/df7-confirm-b ZEROS3_DF7_REVERSE=1 \
  /tmp/df7.test -test.v -test.run '^TestDF7IndependentHistories$' -test.timeout=15m
```
