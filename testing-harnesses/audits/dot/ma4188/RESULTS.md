# MA4188: genuinely external footer frames recover 16KiB suffix savings

Same physical native signed reader and two wide DuckDB fixtures as
MA4176. Sixty-four source rows, eight physical footprint rows and both
family witnesses exact ordinary/race. As intended, the 16KiB pieces
are actual external records, not extra bytes inline in the root.

| Cold application source | Stock | Inline trailer only | External pieces + inline trailer |
|---|---:|---:|---:|
| 384 leaf, 8B trailer | 162,532B | 101,296B | 101,422B |
| 768 leaf, 8B trailer | 156,415B | 95,050B | 95,178B |
| 384 leaf, 16KiB suffix | 162,532B | 162,534B | 129,908B |
| 768 leaf, 16KiB suffix | 156,415B | 156,417B | 123,793B |

Allocated ext4 unchanged for each fixture. Typed page only +136B/+138B
with combined policy, not the +61KB seen when each small frame was
inlined. A 64KiB suffix uses almost all footer pieces and is effectively
flat (slightly larger recipe), not a broad input saving. Direct
component/storage counters and independently exact signed reads are
not device I/O, network timings or workload prevalence.

Qualify the trailer-only branch separately. The combined result is
promising for bounded suffixes; [MA4202](../ma4202/PLAN.md) tests
end-alignment and smaller widths before considering any wider policy.
